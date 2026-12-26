//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	chatrepo "github.com/Evgen-Poloniy/lumina-chat-gateway/internal/repository/postgres"
)

var (
	testDB   *sqlx.DB
	testRepo *chatrepo.PostgresRepository
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	container, err := postgres.Run(
		ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("lumina"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "start postgres container: %v\n", err)

		os.Exit(1)
	}

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		terminate(ctx, container)
		fmt.Fprintf(os.Stderr, "get postgres connection string: %v\n", err)

		os.Exit(1)
	}

	testDB, err = sqlx.Open("pgx", dsn)
	if err == nil {
		err = testDB.PingContext(ctx)
	}

	if err != nil {
		terminate(ctx, container)
		fmt.Fprintf(os.Stderr, "connect to postgres: %v\n", err)

		os.Exit(1)
	}

	if err := applyMigrations(ctx, testDB); err != nil {
		_ = testDB.Close()
		terminate(ctx, container)
		fmt.Fprintf(os.Stderr, "apply migrations: %v\n", err)

		os.Exit(1)
	}

	testRepo = chatrepo.NewPostgresRepository(testDB)

	code := m.Run()

	_ = testDB.Close()
	terminate(ctx, container)

	os.Exit(code)
}

// terminate stops the container and reports an error to stderr.
func terminate(ctx context.Context, container testcontainers.Container) {
	if err := container.Terminate(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "terminate postgres container: %v\n", err)
	}
}

// applyMigrations applies the up migrations in file name order.
func applyMigrations(ctx context.Context, db *sqlx.DB) error {
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "migrations", "*.up.sql"))
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}

	if len(files) == 0 {
		return errors.New("no up migrations found")
	}

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}

		for _, statement := range strings.Split(string(content), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}

			if _, err := db.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("apply %s: %w", file, err)
			}
		}
	}

	return nil
}

// mustCreateChat creates a chat through the repository.
func mustCreateChat(t *testing.T, chatID, userID uuid.UUID, name string) domain.Chat {
	t.Helper()

	created, err := testRepo.CreateChat(context.Background(), &domain.CreateChat{
		ID:     chatID,
		UserID: userID,
		Name:   name,
		Model:  "test-model",
		Effort: domain.EffortHigh,
	})
	if err != nil {
		t.Fatalf("create chat: %v", err)
	}

	return created
}

func TestChatLifecycle(t *testing.T) {
	ctx := context.Background()

	var (
		userID  = uuid.New()
		otherID = uuid.New()
		chatID  = uuid.New()
	)

	created := mustCreateChat(t, chatID, userID, "initial name")
	if created.ID != chatID || created.UserID != userID {
		t.Fatalf("got chat %+v, want id %v and user %v", created, chatID, userID)
	}

	chats, err := testRepo.GetChats(ctx, &domain.GetChats{UserID: userID, Page: 1})
	if err != nil {
		t.Fatalf("get chats: %v", err)
	}

	if len(chats) != 1 || chats[0].ID != chatID {
		t.Fatalf("got chats %+v, want the created chat", chats)
	}

	updated, err := testRepo.UpdateChat(ctx, &domain.UpdateChat{
		ID:     chatID,
		UserID: userID,
		Name:   "new name",
		Model:  "new-model",
		Effort: domain.EffortLow,
	})
	if err != nil {
		t.Fatalf("update chat: %v", err)
	}

	if updated.Name != "new name" || updated.Model != "new-model" || updated.Effort != domain.EffortLow {
		t.Errorf("got updated chat %+v", updated)
	}

	if _, err := testRepo.UpdateChat(ctx, &domain.UpdateChat{
		ID:     chatID,
		UserID: otherID,
		Name:   "hijacked",
		Model:  "new-model",
		Effort: domain.EffortLow,
	}); !errors.Is(err, domain.ErrChatNotFound) {
		t.Errorf("update by another user: got error %v, want %v", err, domain.ErrChatNotFound)
	}

	if err := testRepo.DeleteChat(ctx, chatID, otherID); !errors.Is(err, domain.ErrChatNotFound) {
		t.Errorf("delete by another user: got error %v, want %v", err, domain.ErrChatNotFound)
	}

	if err := testRepo.DeleteChat(ctx, chatID, userID); err != nil {
		t.Fatalf("delete chat: %v", err)
	}

	if err := testRepo.DeleteChat(ctx, chatID, userID); !errors.Is(err, domain.ErrChatNotFound) {
		t.Errorf("delete deleted chat: got error %v, want %v", err, domain.ErrChatNotFound)
	}
}

func TestGetChatsPagination(t *testing.T) {
	ctx := context.Background()

	userID := uuid.New()
	otherID := uuid.New()

	chatIDs := []uuid.UUID{
		uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4b01"),
		uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4b02"),
		uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4b03"),
	}

	for _, id := range chatIDs {
		mustCreateChat(t, id, userID, "chat "+id.String())
	}

	first, err := testRepo.GetChats(ctx, &domain.GetChats{UserID: userID, Limit: 2, Page: 1})
	if err != nil {
		t.Fatalf("get first page: %v", err)
	}

	if len(first) != 2 || first[0].ID != chatIDs[2] || first[1].ID != chatIDs[1] {
		t.Fatalf("got first page %+v, want chats in descending id order", first)
	}

	second, err := testRepo.GetChats(ctx, &domain.GetChats{UserID: userID, Limit: 2, Page: 2})
	if err != nil {
		t.Fatalf("get second page: %v", err)
	}

	if len(second) != 1 || second[0].ID != chatIDs[0] {
		t.Fatalf("got second page %+v, want the oldest chat", second)
	}

	all, err := testRepo.GetChats(ctx, &domain.GetChats{UserID: userID, Page: 1})
	if err != nil {
		t.Fatalf("get all chats: %v", err)
	}

	if len(all) != len(chatIDs) {
		t.Errorf("got %d chats, want %d", len(all), len(chatIDs))
	}

	other, err := testRepo.GetChats(ctx, &domain.GetChats{UserID: otherID, Page: 1})
	if err != nil {
		t.Fatalf("get other user chats: %v", err)
	}

	if len(other) != 0 {
		t.Errorf("got %d chats for another user, want 0", len(other))
	}
}

func TestMessagesPaginationOwnershipAndCascade(t *testing.T) {
	ctx := context.Background()

	var (
		userID  = uuid.New()
		otherID = uuid.New()
		chatID  = uuid.New()
	)

	mustCreateChat(t, chatID, userID, "chat with messages")

	messageIDs := []uuid.UUID{
		uuid.MustParse("019a1b2c-3d4e-7f62-8a9b-0c1d2e3f4c01"),
		uuid.MustParse("019a1b2c-3d4e-7f62-8a9b-0c1d2e3f4c02"),
		uuid.MustParse("019a1b2c-3d4e-7f62-8a9b-0c1d2e3f4c03"),
	}

	for _, id := range messageIDs {
		if _, err := testDB.ExecContext(
			ctx,
			`INSERT INTO messages (id, chat_id, content, model, effort, status)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			id,
			chatID,
			"message "+id.String(),
			"test-model",
			domain.EffortHigh,
			"completed",
		); err != nil {
			t.Fatalf("insert message: %v", err)
		}
	}

	if _, err := testDB.ExecContext(
		ctx,
		`INSERT INTO messages (id, chat_id, content, model, effort, status)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		uuid.New(),
		chatID,
		"invalid effort",
		"test-model",
		"turbo",
		"completed",
	); err == nil {
		t.Error("expected effort check constraint violation")
	}

	first, err := testRepo.GetMessages(ctx, &domain.GetMessages{
		UserID: userID,
		ChatID: chatID,
		Limit:  2,
		Page:   1,
	})
	if err != nil {
		t.Fatalf("get first page: %v", err)
	}

	if len(first) != 2 || first[0].ID != messageIDs[0] || first[1].ID != messageIDs[1] {
		t.Fatalf("got first page %+v, want the first two messages", first)
	}

	second, err := testRepo.GetMessages(ctx, &domain.GetMessages{
		UserID: userID,
		ChatID: chatID,
		Limit:  2,
		Page:   2,
	})
	if err != nil {
		t.Fatalf("get second page: %v", err)
	}

	if len(second) != 1 || second[0].ID != messageIDs[2] {
		t.Fatalf("got second page %+v, want the last message", second)
	}

	all, err := testRepo.GetMessages(ctx, &domain.GetMessages{
		UserID: userID,
		ChatID: chatID,
		Page:   1,
	})
	if err != nil {
		t.Fatalf("get all messages: %v", err)
	}

	if len(all) != len(messageIDs) {
		t.Errorf("got %d messages, want %d", len(all), len(messageIDs))
	}

	if _, err := testRepo.GetMessages(ctx, &domain.GetMessages{
		UserID: otherID,
		ChatID: chatID,
		Page:   1,
	}); !errors.Is(err, domain.ErrChatNotFound) {
		t.Errorf("get messages by another user: got error %v, want %v", err, domain.ErrChatNotFound)
	}

	if err := testRepo.DeleteChat(ctx, chatID, userID); err != nil {
		t.Fatalf("delete chat: %v", err)
	}

	var count int
	if err := testDB.GetContext(
		ctx,
		&count,
		`SELECT COUNT(*) FROM messages WHERE chat_id = $1`,
		chatID,
	); err != nil {
		t.Fatalf("count messages: %v", err)
	}

	if count != 0 {
		t.Errorf("got %d messages after chat deletion, want 0", count)
	}
}
