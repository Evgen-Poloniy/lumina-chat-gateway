package llm

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	mocks "github.com/Evgen-Poloniy/lumina-chat-gateway/internal/service/llm/mocks"
)

func newTestService(chatRepository ChatRepository, publisher PromptRepository) *LLMService {
	return NewLLMService(chatRepository, publisher, &config.LLMConfig{ChatNameMaxLength: 10})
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
	t.Parallel()

	userID := uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")

	repoErr := errors.New("repository error")
	publishErr := errors.New("kafka error")
	prompt := "  this prompt is too long  "

	tests := []struct {
		name        string
		setup       func(repo *mocks.MockChatRepository, publisher *mocks.MockPromptRepository)
		wantName    string
		wantErrCode string
	}{
		{
			name: "success",
			setup: func(repo *mocks.MockChatRepository, publisher *mocks.MockPromptRepository) {
				repo.EXPECT().
					CreateChat(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, chat *domain.CreateChat) (domain.Chat, error) {
						return domain.Chat{
							ID:     chat.ID,
							UserID: chat.UserID,
							Name:   chat.Name,
						}, nil
					})

				publisher.EXPECT().
					PublishRequest(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, message domain.PromptMessage) error {
						if message.UserID != userID {
							t.Errorf("got user id %v, want %v", message.UserID, userID)
						}

						if message.ChatID == uuid.Nil {
							t.Error("chat id was not set")
						}

						if message.Prompt != prompt {
							t.Errorf("got prompt %q, want %q", message.Prompt, prompt)
						}

						if message.Model != "gpt-4o" {
							t.Errorf("got model %q, want %q", message.Model, "gpt-4o")
						}

						if message.Effort != domain.EffortHigh {
							t.Errorf("got effort %q, want %q", message.Effort, domain.EffortHigh)
						}

						return nil
					})
			},
			wantName: "this promp",
		},
		{
			name: "repository error",
			setup: func(repo *mocks.MockChatRepository, _ *mocks.MockPromptRepository) {
				repo.EXPECT().
					CreateChat(gomock.Any(), gomock.Any()).
					Return(domain.Chat{}, repoErr)
			},
			wantErrCode: domain.InternalError,
		},
		{
			name: "publish error",
			setup: func(repo *mocks.MockChatRepository, publisher *mocks.MockPromptRepository) {
				repo.EXPECT().
					CreateChat(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, chat *domain.CreateChat) (domain.Chat, error) {
						return domain.Chat{
							ID:     chat.ID,
							UserID: chat.UserID,
							Name:   chat.Name,
						}, nil
					})

				publisher.EXPECT().
					PublishRequest(gomock.Any(), gomock.Any()).
					Return(publishErr)

				repo.EXPECT().
					DeleteChat(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil)
			},
			wantErrCode: domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			repo := mocks.NewMockChatRepository(ctrl)
			publisher := mocks.NewMockPromptRepository(ctrl)
			tt.setup(repo, publisher)

			service := newTestService(repo, publisher)
			chat := &domain.CreateChat{
				UserID: userID,
				Prompt: prompt,
				Model:  "gpt-4o",
				Effort: domain.EffortHigh,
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
		})
	}
}

func TestLLMService_UpdateChat(t *testing.T) {
	t.Parallel()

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
							Effort: chat.Effort,
						}, nil
					})
			},
			want: domain.Chat{
				ID:     chatID,
				UserID: userID,
				Name:   "new name",
				Model:  "new model",
				Effort: "low",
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
			t.Parallel()

			ctrl := gomock.NewController(t)
			repo := mocks.NewMockChatRepository(ctrl)
			tt.setup(repo)

			service := newTestService(repo, nil)
			chat := &domain.UpdateChat{
				ID:     chatID,
				UserID: userID,
				Name:   "new name",
				Model:  "new model",
				Effort: "low",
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
	t.Parallel()

	var (
		chatID = uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
		userID = uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")
	)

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
					DeleteChat(gomock.Any(), chatID, userID).
					Return(nil)
			},
		},
		{
			name: "chat not found",
			setup: func(repo *mocks.MockChatRepository) {
				repo.EXPECT().
					DeleteChat(gomock.Any(), chatID, userID).
					Return(domain.ErrChatNotFound)
			},
			wantErrCode: domain.ChatNotFound,
		},
		{
			name: "repository error",
			setup: func(repo *mocks.MockChatRepository) {
				repo.EXPECT().
					DeleteChat(gomock.Any(), chatID, userID).
					Return(repoErr)
			},
			wantErrCode: domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			repo := mocks.NewMockChatRepository(ctrl)
			tt.setup(repo)

			service := newTestService(repo, nil)

			err := service.DeleteChat(context.Background(), chatID, userID)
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
	t.Parallel()

	message := domain.PromptMessage{
		UserID: uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b"),
		ChatID: uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b"),
		Prompt: "hello",
		Model:  "gpt-4o",
		Effort: domain.EffortHigh,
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
			t.Parallel()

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

// testMessages returns n messages with sequential IDs.
func testMessages(n int) []domain.Message {
	chatID := uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
	createdAt := time.Date(2026, time.November, 21, 12, 0, 0, 0, time.UTC)

	messages := make([]domain.Message, 0, n)

	for range n {
		messages = append(messages, domain.Message{
			ID:        uuid.New(),
			ChatID:    chatID,
			Content:   "message",
			Effort:    domain.EffortMedium,
			Status:    "completed",
			CreatedAt: createdAt,
		})
	}

	return messages
}

func TestLLMService_GetMessages(t *testing.T) {
	t.Parallel()

	var (
		userID = uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")
		chatID = uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
	)

	repoErr := errors.New("repository error")
	messages := testMessages(2)

	tests := []struct {
		name         string
		limit        int
		page         int
		messages     []domain.Message
		repoErr      error
		wantPage     int
		wantLimit    int
		wantMessages []domain.Message
		wantErrCode  string
	}{
		{
			name:         "success",
			limit:        10,
			page:         2,
			messages:     messages,
			wantPage:     2,
			wantLimit:    10,
			wantMessages: messages,
		},
		{
			name:         "default page",
			limit:        0,
			page:         0,
			messages:     messages,
			wantPage:     1,
			wantMessages: messages,
		},
		{
			name:         "negative page",
			limit:        10,
			page:         -5,
			messages:     messages,
			wantPage:     1,
			wantLimit:    10,
			wantMessages: messages,
		},
		{
			name:      "limit is clamped",
			limit:     domain.MaxPageLimit + 50,
			page:      1,
			messages:  nil,
			wantPage:  1,
			wantLimit: domain.MaxPageLimit,
		},
		{
			name:        "chat not found",
			limit:       10,
			page:        1,
			repoErr:     domain.ErrChatNotFound,
			wantPage:    1,
			wantLimit:   10,
			wantErrCode: domain.ChatNotFound,
		},
		{
			name:        "repository error",
			limit:       10,
			page:        1,
			repoErr:     repoErr,
			wantPage:    1,
			wantLimit:   10,
			wantErrCode: domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			repo := mocks.NewMockChatRepository(ctrl)

			repo.EXPECT().
				GetMessages(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, params *domain.GetMessages) ([]domain.Message, error) {
					if params.UserID != userID {
						t.Errorf("got user id %v, want %v", params.UserID, userID)
					}

					if params.ChatID != chatID {
						t.Errorf("got chat id %v, want %v", params.ChatID, chatID)
					}

					if params.Page != tt.wantPage {
						t.Errorf("got page %d, want %d", params.Page, tt.wantPage)
					}

					if params.Limit != tt.wantLimit {
						t.Errorf("got limit %d, want %d", params.Limit, tt.wantLimit)
					}

					return tt.messages, tt.repoErr
				})

			service := NewLLMService(repo, nil, &config.LLMConfig{})

			got, err := service.GetMessages(context.Background(), &domain.GetMessages{
				UserID: userID,
				ChatID: chatID,
				Limit:  tt.limit,
				Page:   tt.page,
			})
			if tt.wantErrCode != "" {
				assertAppError(t, err, tt.wantErrCode)
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got) != len(tt.wantMessages) {
				t.Fatalf("got %d messages, want %d", len(got), len(tt.wantMessages))
			}

			for i := range got {
				if got[i] != tt.wantMessages[i] {
					t.Errorf("message %d = %+v, want %+v", i, got[i], tt.wantMessages[i])
				}
			}
		})
	}
}

func TestLLMService_GetChats(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")

	repoErr := errors.New("repository error")

	chats := []domain.Chat{
		{
			ID:     uuid.MustParse("019a1b2c-3d4e-7f62-8a9b-0c1d2e3f4a5d"),
			UserID: userID,
			Name:   "first chat",
			Model:  "gpt-4o",
			Effort: domain.EffortHigh,
		},
	}

	tests := []struct {
		name        string
		limit       int
		page        int
		chats       []domain.Chat
		repoErr     error
		wantLimit   int
		wantPage    int
		wantChats   []domain.Chat
		wantErrCode string
	}{
		{
			name:      "success",
			limit:     10,
			page:      2,
			chats:     chats,
			wantLimit: 10,
			wantPage:  2,
			wantChats: chats,
		},
		{
			name:      "limit is not set",
			limit:     0,
			page:      0,
			chats:     chats,
			wantPage:  1,
			wantChats: chats,
		},
		{
			name:      "limit is clamped",
			limit:     domain.MaxPageLimit + 50,
			page:      1,
			chats:     nil,
			wantLimit: domain.MaxPageLimit,
			wantPage:  1,
		},
		{
			name:        "repository error",
			limit:       10,
			page:        1,
			repoErr:     repoErr,
			wantLimit:   10,
			wantPage:    1,
			wantErrCode: domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			repo := mocks.NewMockChatRepository(ctrl)

			repo.EXPECT().
				GetChats(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, params *domain.GetChats) ([]domain.Chat, error) {
					if params.UserID != userID {
						t.Errorf("got user id %v, want %v", params.UserID, userID)
					}

					if params.Limit != tt.wantLimit {
						t.Errorf("got limit %d, want %d", params.Limit, tt.wantLimit)
					}

					if params.Page != tt.wantPage {
						t.Errorf("got page %d, want %d", params.Page, tt.wantPage)
					}

					return tt.chats, tt.repoErr
				})

			service := NewLLMService(repo, nil, &config.LLMConfig{})

			got, err := service.GetChats(context.Background(), &domain.GetChats{
				UserID: userID,
				Limit:  tt.limit,
				Page:   tt.page,
			})
			if tt.wantErrCode != "" {
				assertAppError(t, err, tt.wantErrCode)
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.wantChats) {
				t.Errorf("got chats %+v, want %+v", got, tt.wantChats)
			}
		})
	}
}
