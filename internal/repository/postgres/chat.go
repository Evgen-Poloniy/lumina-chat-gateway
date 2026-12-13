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
	Effort string    `db:"effort"`
}

// CreateChat creates a chat and returns it.
func (r *PostgresRepository) CreateChat(ctx context.Context, chat *domain.CreateChat) (domain.Chat, error) {
	const insertChatQuery = `
		INSERT INTO chats (id, user_id, name, model, effort)
		VALUES (:id, :user_id, :name, :model, :effort)
		RETURNING id, user_id, name, model, effort, created_at`

	params := createChat{
		ID:     chat.ID,
		UserID: chat.UserID,
		Name:   chat.Name,
		Model:  chat.Model,
		Effort: chat.Effort,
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
		&created.Effort,
		&created.CreatedAt,
	); err != nil {
		return domain.Chat{}, fmt.Errorf("insert chat: %w", err)
	}

	return created, nil
}

// updateChat contains the data required to update a chat.
type updateChat struct {
	ID     uuid.UUID `db:"id"`
	UserID uuid.UUID `db:"user_id"`
	Name   string    `db:"name"`
	Model  string    `db:"model"`
	Effort string    `db:"effort"`
}

// UpdateChat updates a chat's name, model and effort and returns it.
func (r *PostgresRepository) UpdateChat(ctx context.Context, chat *domain.UpdateChat) (domain.Chat, error) {
	const updateChatQuery = `
		UPDATE chats
		SET name = :name, model = :model, effort = :effort
		WHERE id = :id AND user_id = :user_id
		RETURNING id, user_id, name, model, effort, created_at`

	params := updateChat{
		ID:     chat.ID,
		UserID: chat.UserID,
		Name:   chat.Name,
		Model:  chat.Model,
		Effort: chat.Effort,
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
		&updated.Effort,
		&updated.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Chat{}, domain.ErrChatNotFound
		}

		return domain.Chat{}, fmt.Errorf("update chat: %w", err)
	}

	return updated, nil
}

// GetMessages returns messages of a chat owned by the user, ordered by ID.
func (r *PostgresRepository) GetMessages(
	ctx context.Context,
	params *domain.GetMessages,
) ([]domain.Message, error) {
	const ownedQuery = `SELECT EXISTS (SELECT 1 FROM chats WHERE id = $1 AND user_id = $2)`

	var owned bool
	if err := r.db.QueryRowxContext(
		ctx,
		r.db.Rebind(ownedQuery),
		params.ChatID,
		params.UserID,
	).Scan(&owned); err != nil {
		return nil, fmt.Errorf("check chat owner: %w", err)
	}

	if !owned {
		return nil, domain.ErrChatNotFound
	}

	const query = `
		SELECT id, chat_id, content, model, effort, status, created_at
		FROM messages
		WHERE chat_id = $1
		ORDER BY id
		LIMIT $2 OFFSET $3`

	var limit *int
	if params.Limit > 0 {
		limit = &params.Limit
	}

	rows, err := r.db.QueryxContext(
		ctx,
		r.db.Rebind(query),
		params.ChatID,
		limit,
		(params.Page-1)*params.Limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query messages: %w", err)
	}

	defer func() {
		_ = rows.Close()
	}()

	messages := make([]domain.Message, 0, params.Limit)

	for rows.Next() {
		var message domain.Message
		if err := rows.Scan(
			&message.ID,
			&message.ChatID,
			&message.Content,
			&message.Model,
			&message.Effort,
			&message.Status,
			&message.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}

		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate messages: %w", err)
	}

	return messages, nil
}

// GetChats returns a user's chats ordered from newest to oldest.
func (r *PostgresRepository) GetChats(ctx context.Context, params *domain.GetChats) ([]domain.Chat, error) {
	const query = `
		SELECT id, user_id, name, model, effort, created_at
		FROM chats
		WHERE user_id = $1
		ORDER BY id DESC
		LIMIT $2 OFFSET $3`

	var limit *int
	if params.Limit > 0 {
		limit = &params.Limit
	}

	rows, err := r.db.QueryxContext(
		ctx,
		r.db.Rebind(query),
		params.UserID,
		limit,
		(params.Page-1)*params.Limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query chats: %w", err)
	}

	defer func() {
		_ = rows.Close()
	}()

	chats := make([]domain.Chat, 0, params.Limit)

	for rows.Next() {
		var chat domain.Chat
		if err := rows.Scan(
			&chat.ID,
			&chat.UserID,
			&chat.Name,
			&chat.Model,
			&chat.Effort,
			&chat.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan chat: %w", err)
		}

		chats = append(chats, chat)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chats: %w", err)
	}

	return chats, nil
}

// DeleteChat deletes a chat owned by the user.
func (r *PostgresRepository) DeleteChat(ctx context.Context, id, userID uuid.UUID) error {
	const deleteChatQuery = `DELETE FROM chats WHERE id = $1 AND user_id = $2`

	result, err := r.db.ExecContext(ctx, r.db.Rebind(deleteChatQuery), id, userID)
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
