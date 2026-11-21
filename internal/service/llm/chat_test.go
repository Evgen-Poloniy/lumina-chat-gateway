package llm

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	mocks "github.com/Evgen-Poloniy/lumina-chat-gateway/internal/service/llm/mocks"
)

func newTestService(chatRepository ChatRepository) *LLMService {
	return NewLLMService(chatRepository, nil, &config.LLMConfig{ChatNameMaxLength: 10})
}

// assertAppError checks that err is an application error with the expected code.
func assertAppError(t *testing.T, err error, wantCode string) {
	t.Helper()

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	appErr, ok := errors.AsType[*domain.AppError](err)
	if !ok {
		t.Fatalf("expected *domain.AppError, got %T", err)
	}

	if appErr.Code != wantCode {
		t.Errorf("got error code %q, want %q", appErr.Code, wantCode)
	}
}

func TestLLMService_CreateChat(t *testing.T) {
	userID := uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")

	repoErr := errors.New("repository error")
	prompt := "  this prompt is too long  "

	tests := []struct {
		name        string
		setup       func(repo *mocks.MockChatRepository)
		wantName    string
		wantErrCode string
	}{
		{
			name: "success",
			setup: func(repo *mocks.MockChatRepository) {
				repo.EXPECT().
					CreateChat(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, chat *domain.CreateChat) (domain.Chat, error) {
						return domain.Chat{
							ID:     chat.ID,
							UserID: chat.UserID,
							Name:   chat.Name,
							Model:  chat.Model,
						}, nil
					})
			},
			wantName: "this promp",
		},
		{
			name: "repository error",
			setup: func(repo *mocks.MockChatRepository) {
				repo.EXPECT().
					CreateChat(gomock.Any(), gomock.Any()).
					Return(domain.Chat{}, repoErr)
			},
			wantErrCode: domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mocks.NewMockChatRepository(ctrl)
			tt.setup(repo)

			service := newTestService(repo)
			chat := &domain.CreateChat{
				UserID: userID,
				Prompt: prompt,
				Model:  "gpt-4o",
			}

			got, err := service.CreateChat(context.Background(), chat)
			if tt.wantErrCode != "" {
				assertAppError(t, err, tt.wantErrCode)
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got.ID == uuid.Nil {
				t.Error("chat id was not generated")
			}

			if got.ID != chat.ID {
				t.Errorf("got chat id %v, want %v", got.ID, chat.ID)
			}

			if got.Name != tt.wantName {
				t.Errorf("got chat name %q, want %q", got.Name, tt.wantName)
			}

			if got.Model != "gpt-4o" {
				t.Errorf("got chat model %q, want %q", got.Model, "gpt-4o")
			}
		})
	}
}

func TestLLMService_UpdateChat(t *testing.T) {
	var (
		chatID = uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
		userID = uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")
	)

	repoErr := errors.New("repository error")

	tests := []struct {
		name        string
		setup       func(repo *mocks.MockChatRepository)
		want        domain.Chat
		wantErrCode string
	}{
		{
			name: "success",
			setup: func(repo *mocks.MockChatRepository) {
				repo.EXPECT().
					UpdateChat(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, chat *domain.UpdateChat) (domain.Chat, error) {
						return domain.Chat{
							ID:     chat.ID,
							UserID: userID,
							Name:   chat.Name,
							Model:  chat.Model,
						}, nil
					})
			},
			want: domain.Chat{
				ID:     chatID,
				UserID: userID,
				Name:   "new name",
				Model:  "new model",
			},
		},
		{
			name: "chat not found",
			setup: func(repo *mocks.MockChatRepository) {
				repo.EXPECT().
					UpdateChat(gomock.Any(), gomock.Any()).
					Return(domain.Chat{}, domain.ErrChatNotFound)
			},
			wantErrCode: domain.ChatNotFound,
		},
		{
			name: "repository error",
			setup: func(repo *mocks.MockChatRepository) {
				repo.EXPECT().
					UpdateChat(gomock.Any(), gomock.Any()).
					Return(domain.Chat{}, repoErr)
			},
			wantErrCode: domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mocks.NewMockChatRepository(ctrl)
			tt.setup(repo)

			service := newTestService(repo)
			chat := &domain.UpdateChat{
				ID:    chatID,
				Name:  "new name",
				Model: "new model",
			}

			got, err := service.UpdateChat(context.Background(), chat)
			if tt.wantErrCode != "" {
				assertAppError(t, err, tt.wantErrCode)
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Errorf("got chat %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLLMService_DeleteChat(t *testing.T) {
	chatID := uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
	repoErr := errors.New("repository error")

	tests := []struct {
		name        string
		setup       func(repo *mocks.MockChatRepository)
		wantErrCode string
	}{
		{
			name: "success",
			setup: func(repo *mocks.MockChatRepository) {
				repo.EXPECT().
					DeleteChat(gomock.Any(), chatID).
					Return(nil)
			},
		},
		{
			name: "chat not found",
			setup: func(repo *mocks.MockChatRepository) {
				repo.EXPECT().
					DeleteChat(gomock.Any(), chatID).
					Return(domain.ErrChatNotFound)
			},
			wantErrCode: domain.ChatNotFound,
		},
		{
			name: "repository error",
			setup: func(repo *mocks.MockChatRepository) {
				repo.EXPECT().
					DeleteChat(gomock.Any(), chatID).
					Return(repoErr)
			},
			wantErrCode: domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mocks.NewMockChatRepository(ctrl)
			tt.setup(repo)

			service := newTestService(repo)

			err := service.DeleteChat(context.Background(), chatID)
			if tt.wantErrCode != "" {
				assertAppError(t, err, tt.wantErrCode)
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestLLMService_SendMessage(t *testing.T) {
	message := domain.PromptMessage{
		UserID: uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b"),
		ChatID: uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b"),
		Prompt: "hello",
		Model:  "gpt-4o",
	}

	tests := []struct {
		name       string
		publishErr error
		wantCode   string
	}{
		{
			name: "success",
		},
		{
			name:       "publish error",
			publishErr: errors.New("kafka error"),
			wantCode:   domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			prompt := mocks.NewMockPromptRepository(ctrl)
			prompt.EXPECT().
				PublishRequest(gomock.Any(), message).
				Return(tt.publishErr)

			service := NewLLMService(nil, prompt, &config.LLMConfig{})

			err := service.PromptMessage(context.Background(), message)
			if tt.publishErr == nil {
				if err != nil {
					t.Fatalf("got error %v, want nil", err)
				}

				return
			}

			if err == nil {
				t.Fatal("got nil error, want application error")
			}

			var appErr *domain.AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("got error %T, want *domain.AppError", err)
			}

			if appErr.Code != tt.wantCode {
				t.Errorf("got error code %q, want %q", appErr.Code, tt.wantCode)
			}
		})
	}
}
