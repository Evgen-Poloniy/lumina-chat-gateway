package postgres

import (
	"context"
	"database/sql"
	"errors"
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
		VALUES (:id, :user_id, :name, :model)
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

// updateChat contains the data required to update a chat.
type updateChat struct {
	ID    uuid.UUID `db:"id"`
	Name  string    `db:"name"`
	Model string    `db:"model"`
}

// UpdateChat updates a chat's name and model and returns it.
func (r *PostgresRepository) UpdateChat(ctx context.Context, chat *domain.UpdateChat) (domain.Chat, error) {
	const updateChatQuery = `
		UPDATE chats
		SET name = :name, model = :model
		WHERE id = :id
		RETURNING id, user_id, name, model, created_at`

	params := updateChat{
		ID:    chat.ID,
		Name:  chat.Name,
		Model: chat.Model,
	}

	query, args, err := sqlx.Named(updateChatQuery, params)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("build update chat query: %w", err)
	}

	var updated domain.Chat
	if err := r.db.QueryRowxContext(ctx, r.db.Rebind(query), args...).Scan(
		&updated.ID,
		&updated.UserID,
		&updated.Name,
		&updated.Model,
		&updated.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Chat{}, domain.ErrChatNotFound
		}

		return domain.Chat{}, fmt.Errorf("update chat: %w", err)
	}

	return updated, nil
}

// DeleteChat deletes a chat by ID.
func (r *PostgresRepository) DeleteChat(ctx context.Context, id uuid.UUID) error {
	const deleteChatQuery = `DELETE FROM chats WHERE id = $1`

	result, err := r.db.ExecContext(ctx, r.db.Rebind(deleteChatQuery), id)
	if err != nil {
		return fmt.Errorf("delete chat: %w", err)
	}

	deleted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get deleted rows count: %w", err)
	}

	if deleted == 0 {
		return domain.ErrChatNotFound
	}

	return nil
}
