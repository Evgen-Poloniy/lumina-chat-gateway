package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// createChat contains the data required to insert a chat.
type createChat struct {
	ID     uuid.UUID `db:"id"`
	UserID uuid.UUID `db:"user_id"`
	Name   string    `db:"name"`
	Model  string    `db:"model"`
}

// CreateChat creates a chat and returns it.
func (r *PostgresRepository) CreateChat(ctx context.Context, chat *domain.CreateChat) (domain.Chat, error) {
	const insertChatQuery = `
		INSERT INTO chats (id, user_id, name, model)
		VALUES (:user_id, :name, :model)
		RETURNING id, user_id, name, model, created_at`

	params := createChat{
		ID:     chat.ID,
		UserID: chat.UserID,
		Name:   chat.Name,
		Model:  chat.Model,
	}

	query, args, err := sqlx.Named(insertChatQuery, params)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("build create chat query: %w", err)
	}

	var created domain.Chat
	if err := r.db.QueryRowxContext(ctx, r.db.Rebind(query), args...).Scan(
		&created.ID,
		&created.UserID,
		&created.Name,
		&created.Model,
		&created.CreatedAt,
	); err != nil {
		return domain.Chat{}, fmt.Errorf("insert chat: %w", err)
	}

	return created, nil
}
