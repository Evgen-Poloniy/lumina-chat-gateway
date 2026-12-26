package postgres

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// newTestRepository creates a repository backed by sqlmock.
func newTestRepository(t *testing.T) (*PostgresRepository, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("create sql mock: %v", err)
	}

	t.Cleanup(func() {
		_ = db.Close()
	})

	return NewPostgresRepository(sqlx.NewDb(db, "pgx")), mock
}

func TestPostgresRepository_CreateChat(t *testing.T) {
	t.Parallel()

	const createChatQuery = `
		INSERT INTO chats (id, user_id, name, model, effort)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, name, model, effort, created_at`

	var (
		chatID    = uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
		userID    = uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")
		createdAt = time.Date(2026, time.November, 11, 12, 0, 0, 0, time.UTC)
	)

	chat := &domain.CreateChat{
		ID:     chatID,
		UserID: userID,
		Name:   "test chat",
		Model:  "gpt-4o",
		Effort: "high",
	}

	want := domain.Chat{
		ID:        chatID,
		UserID:    userID,
		Name:      "test chat",
		Model:     "gpt-4o",
		Effort:    "high",
		CreatedAt: createdAt,
	}

	tests := []struct {
		name    string
		setup   func(mock sqlmock.Sqlmock)
		want    domain.Chat
		wantErr bool
	}{
		{
			name: "success",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(createChatQuery).
					WithArgs(chatID, userID, "test chat", "gpt-4o", "high").
					WillReturnRows(sqlmock.NewRows(
						[]string{"id", "user_id", "name", "model", "effort", "created_at"},
					).AddRow(chatID.String(), userID.String(), "test chat", "gpt-4o", "high", createdAt))
			},
			want: want,
		},
		{
			name: "query error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(createChatQuery).
					WithArgs(chatID, userID, "test chat", "gpt-4o", "high").
					WillReturnError(errors.New("db error"))
			},
			wantErr: true,
		},
		{
			name: "scan error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(createChatQuery).
					WithArgs(chatID, userID, "test chat", "gpt-4o", "high").
					WillReturnRows(sqlmock.NewRows(
						[]string{"id", "user_id", "name", "model", "effort", "created_at"},
					).AddRow("invalid-uuid", userID.String(), "test chat", "gpt-4o", "high", createdAt))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo, mock := newTestRepository(t)
			tt.setup(mock)

			got, err := repo.CreateChat(context.Background(), chat)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("got chat %+v, want %+v", got, tt.want)
				}
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet sql expectations: %v", err)
			}
		})
	}
}

func TestPostgresRepository_UpdateChat(t *testing.T) {
	t.Parallel()

	const updateChatQuery = `
		UPDATE chats
		SET name = $1, model = $2, effort = $3
		WHERE id = $4 AND user_id = $5
		RETURNING id, user_id, name, model, effort, created_at`

	var (
		chatID    = uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
		userID    = uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")
		createdAt = time.Date(2026, time.November, 11, 12, 0, 0, 0, time.UTC)
	)

	chat := &domain.UpdateChat{
		ID:     chatID,
		UserID: userID,
		Name:   "new name",
		Model:  "new model",
		Effort: "low",
	}

	want := domain.Chat{
		ID:        chatID,
		UserID:    userID,
		Name:      "new name",
		Model:     "new model",
		Effort:    "low",
		CreatedAt: createdAt,
	}

	tests := []struct {
		name      string
		setup     func(mock sqlmock.Sqlmock)
		want      domain.Chat
		wantErr   bool
		wantErrIs error
	}{
		{
			name: "success",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(updateChatQuery).
					WithArgs("new name", "new model", "low", chatID, userID).
					WillReturnRows(sqlmock.NewRows(
						[]string{"id", "user_id", "name", "model", "effort", "created_at"},
					).AddRow(chatID.String(), userID.String(), "new name", "new model", "low", createdAt))
			},
			want: want,
		},
		{
			name: "chat not found",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(updateChatQuery).
					WithArgs("new name", "new model", "low", chatID, userID).
					WillReturnError(sql.ErrNoRows)
			},
			wantErr:   true,
			wantErrIs: domain.ErrChatNotFound,
		},
		{
			name: "query error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(updateChatQuery).
					WithArgs("new name", "new model", "low", chatID, userID).
					WillReturnError(errors.New("db error"))
			},
			wantErr: true,
		},
		{
			name: "scan error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(updateChatQuery).
					WithArgs("new name", "new model", "low", chatID, userID).
					WillReturnRows(sqlmock.NewRows(
						[]string{"id", "user_id", "name", "model", "effort", "created_at"},
					).AddRow("invalid-uuid", userID.String(), "new name", "new model", "low", createdAt))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo, mock := newTestRepository(t)
			tt.setup(mock)

			got, err := repo.UpdateChat(context.Background(), chat)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
					t.Errorf("got error %v, want %v", err, tt.wantErrIs)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("got chat %+v, want %+v", got, tt.want)
				}
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet sql expectations: %v", err)
			}
		})
	}
}

func TestPostgresRepository_DeleteChat(t *testing.T) {
	t.Parallel()

	const deleteChatQuery = `DELETE FROM chats WHERE id = $1 AND user_id = $2`

	var (
		chatID = uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
		userID = uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")
	)

	tests := []struct {
		name      string
		setup     func(mock sqlmock.Sqlmock)
		wantErr   bool
		wantErrIs error
	}{
		{
			name: "success",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(deleteChatQuery).
					WithArgs(chatID, userID).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
		},
		{
			name: "chat not found",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(deleteChatQuery).
					WithArgs(chatID, userID).
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			wantErr:   true,
			wantErrIs: domain.ErrChatNotFound,
		},
		{
			name: "exec error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(deleteChatQuery).
					WithArgs(chatID, userID).
					WillReturnError(errors.New("db error"))
			},
			wantErr: true,
		},
		{
			name: "rows affected error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(deleteChatQuery).
					WithArgs(chatID, userID).
					WillReturnResult(sqlmock.NewErrorResult(errors.New("rows affected error")))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo, mock := newTestRepository(t)
			tt.setup(mock)

			err := repo.DeleteChat(context.Background(), chatID, userID)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
					t.Errorf("got error %v, want %v", err, tt.wantErrIs)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet sql expectations: %v", err)
			}
		})
	}
}

func TestPostgresRepository_GetMessages(t *testing.T) {
	t.Parallel()

	const (
		ownedQuery = `SELECT EXISTS (SELECT 1 FROM chats WHERE id = $1 AND user_id = $2)`
		query      = `
		SELECT id, chat_id, content, model, effort, status, created_at
		FROM messages
		WHERE chat_id = $1
		ORDER BY id
		LIMIT $2 OFFSET $3`
	)

	var (
		userID    = uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")
		chatID    = uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
		createdAt = time.Date(2026, time.November, 21, 12, 0, 0, 0, time.UTC)
	)

	messageColumns := []string{"id", "chat_id", "content", "model", "effort", "status", "created_at"}

	messages := []domain.Message{
		{
			ID:        uuid.MustParse("019a1b2c-3d4e-7f62-8a9b-0c1d2e3f4a5d"),
			ChatID:    chatID,
			Content:   "hello",
			Model:     "gpt-4o",
			Effort:    "medium",
			Status:    "completed",
			CreatedAt: createdAt,
		},
	}

	expectOwned := func(mock sqlmock.Sqlmock, owned bool) {
		mock.ExpectQuery(ownedQuery).
			WithArgs(chatID, userID).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(owned))
	}

	expectMessages := func(mock sqlmock.Sqlmock, args ...driver.Value) {
		mock.ExpectQuery(query).
			WithArgs(args...).
			WillReturnRows(sqlmock.NewRows(messageColumns).
				AddRow(messages[0].ID.String(), chatID.String(), "hello", "gpt-4o", "medium", "completed", createdAt))
	}

	tests := []struct {
		name    string
		params  *domain.GetMessages
		setup   func(mock sqlmock.Sqlmock)
		want    []domain.Message
		wantErr bool
		errIs   error
	}{
		{
			name: "without limit",
			params: &domain.GetMessages{
				UserID: userID,
				ChatID: chatID,
				Page:   1,
			},
			setup: func(mock sqlmock.Sqlmock) {
				expectOwned(mock, true)
				expectMessages(mock, chatID, nil, 0)
			},
			want: messages,
		},
		{
			name: "first page",
			params: &domain.GetMessages{
				UserID: userID,
				ChatID: chatID,
				Limit:  2,
				Page:   1,
			},
			setup: func(mock sqlmock.Sqlmock) {
				expectOwned(mock, true)
				expectMessages(mock, chatID, 2, 0)
			},
			want: messages,
		},
		{
			name: "next page",
			params: &domain.GetMessages{
				UserID: userID,
				ChatID: chatID,
				Limit:  2,
				Page:   3,
			},
			setup: func(mock sqlmock.Sqlmock) {
				expectOwned(mock, true)
				expectMessages(mock, chatID, 2, 4)
			},
			want: messages,
		},
		{
			name: "chat not found",
			params: &domain.GetMessages{
				UserID: userID,
				ChatID: chatID,
				Page:   1,
			},
			setup: func(mock sqlmock.Sqlmock) {
				expectOwned(mock, false)
			},
			wantErr: true,
			errIs:   domain.ErrChatNotFound,
		},
		{
			name: "ownership query error",
			params: &domain.GetMessages{
				UserID: userID,
				ChatID: chatID,
				Page:   1,
			},
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(ownedQuery).
					WithArgs(chatID, userID).
					WillReturnError(errors.New("db error"))
			},
			wantErr: true,
		},
		{
			name: "query error",
			params: &domain.GetMessages{
				UserID: userID,
				ChatID: chatID,
				Page:   1,
			},
			setup: func(mock sqlmock.Sqlmock) {
				expectOwned(mock, true)
				mock.ExpectQuery(query).
					WithArgs(chatID, nil, 0).
					WillReturnError(errors.New("db error"))
			},
			wantErr: true,
		},
		{
			name: "scan error",
			params: &domain.GetMessages{
				UserID: userID,
				ChatID: chatID,
				Page:   1,
			},
			setup: func(mock sqlmock.Sqlmock) {
				expectOwned(mock, true)
				mock.ExpectQuery(query).
					WithArgs(chatID, nil, 0).
					WillReturnRows(sqlmock.NewRows(messageColumns).
						AddRow("invalid-uuid", chatID.String(), "hello", "gpt-4o", "medium", "completed", createdAt))
			},
			wantErr: true,
		},
		{
			name: "rows error",
			params: &domain.GetMessages{
				UserID: userID,
				ChatID: chatID,
				Page:   1,
			},
			setup: func(mock sqlmock.Sqlmock) {
				expectOwned(mock, true)
				mock.ExpectQuery(query).
					WithArgs(chatID, nil, 0).
					WillReturnRows(sqlmock.NewRows(messageColumns).
						AddRow(messages[0].ID.String(), chatID.String(), "hello", "gpt-4o", "medium", "completed", createdAt).
						RowError(0, errors.New("rows error")))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo, mock := newTestRepository(t)
			tt.setup(mock)

			got, err := repo.GetMessages(context.Background(), tt.params)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if tt.errIs != nil && !errors.Is(err, tt.errIs) {
					t.Errorf("got error %v, want %v", err, tt.errIs)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("got messages %+v, want %+v", got, tt.want)
				}
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet sql expectations: %v", err)
			}
		})
	}
}

func TestPostgresRepository_GetChats(t *testing.T) {
	t.Parallel()

	const query = `
		SELECT id, user_id, name, model, effort, created_at
		FROM chats
		WHERE user_id = $1
		ORDER BY id DESC
		LIMIT $2 OFFSET $3`

	var (
		userID    = uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")
		createdAt = time.Date(2026, time.November, 21, 12, 0, 0, 0, time.UTC)
	)

	chatColumns := []string{"id", "user_id", "name", "model", "effort", "created_at"}

	chats := []domain.Chat{
		{
			ID:        uuid.MustParse("019a1b2c-3d4e-7f62-8a9b-0c1d2e3f4a5d"),
			UserID:    userID,
			Name:      "first chat",
			Model:     "gpt-4o",
			Effort:    "high",
			CreatedAt: createdAt,
		},
		{
			ID:        uuid.MustParse("019a1b2c-3d4e-7f62-8a9b-0c1d2e3f4a5c"),
			UserID:    userID,
			Name:      "second chat",
			Model:     "gpt-4o",
			Effort:    "medium",
			CreatedAt: createdAt,
		},
	}

	tests := []struct {
		name    string
		params  *domain.GetChats
		setup   func(mock sqlmock.Sqlmock)
		want    []domain.Chat
		wantErr bool
	}{
		{
			name: "without limit",
			params: &domain.GetChats{
				UserID: userID,
				Page:   1,
			},
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).
					WithArgs(userID, nil, 0).
					WillReturnRows(sqlmock.NewRows(chatColumns).
						AddRow(chats[0].ID.String(), userID.String(), "first chat", "gpt-4o", "high", createdAt).
						AddRow(chats[1].ID.String(), userID.String(), "second chat", "gpt-4o", "medium", createdAt))
			},
			want: chats,
		},
		{
			name: "first page",
			params: &domain.GetChats{
				UserID: userID,
				Limit:  1,
				Page:   1,
			},
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).
					WithArgs(userID, 1, 0).
					WillReturnRows(sqlmock.NewRows(chatColumns).
						AddRow(chats[0].ID.String(), userID.String(), "first chat", "gpt-4o", "high", createdAt))
			},
			want: chats[:1],
		},
		{
			name: "next page",
			params: &domain.GetChats{
				UserID: userID,
				Limit:  1,
				Page:   2,
			},
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).
					WithArgs(userID, 1, 1).
					WillReturnRows(sqlmock.NewRows(chatColumns).
						AddRow(chats[1].ID.String(), userID.String(), "second chat", "gpt-4o", "medium", createdAt))
			},
			want: chats[1:],
		},
		{
			name: "query error",
			params: &domain.GetChats{
				UserID: userID,
				Page:   1,
			},
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).
					WithArgs(userID, nil, 0).
					WillReturnError(errors.New("db error"))
			},
			wantErr: true,
		},
		{
			name: "scan error",
			params: &domain.GetChats{
				UserID: userID,
				Page:   1,
			},
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).
					WithArgs(userID, nil, 0).
					WillReturnRows(sqlmock.NewRows(chatColumns).
						AddRow("invalid-uuid", userID.String(), "first chat", "gpt-4o", "high", createdAt))
			},
			wantErr: true,
		},
		{
			name: "rows error",
			params: &domain.GetChats{
				UserID: userID,
				Page:   1,
			},
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).
					WithArgs(userID, nil, 0).
					WillReturnRows(sqlmock.NewRows(chatColumns).
						AddRow(chats[0].ID.String(), userID.String(), "first chat", "gpt-4o", "high", createdAt).
						RowError(0, errors.New("rows error")))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo, mock := newTestRepository(t)
			tt.setup(mock)

			got, err := repo.GetChats(context.Background(), tt.params)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("got chats %+v, want %+v", got, tt.want)
				}
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet sql expectations: %v", err)
			}
		})
	}
}
