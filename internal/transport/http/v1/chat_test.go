package v1

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http/middleware"
	mocks "github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http/v1/mocks"
)

// testUserID is the authenticated user ID set by the test middleware.
var testUserID = uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")

// errorResp is the error response body.
type errorResp struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// newTestRouter creates a router with the real handler and error middleware.
// The user middleware simulates an authenticated request.
func newTestRouter(service LLMService) *gin.Engine {
	router := gin.New()
	router.Use(middleware.ErrorHandler())
	router.Use(func(c *gin.Context) {
		c.Set("user_id", testUserID)
		c.Next()
	})
	NewHandler(&config.CORSConfig{}, &config.AuthConfig{}, nil, service).RegisterRoutes(router)

	return router
}

// assertErrorCode checks the error response code.
func assertErrorCode(t *testing.T, body []byte, wantCode string) {
	t.Helper()

	var resp errorResp
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}

	if resp.Code != wantCode {
		t.Errorf("got error code %q, want %q", resp.Code, wantCode)
	}
}

func TestHandler_createChat(t *testing.T) {
	t.Parallel()

	chatID := uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")

	validBody := `{"prompt":"hello","model":"gpt-4o"}`

	tests := []struct {
		name       string
		body       string
		setup      func(service *mocks.MockLLMService)
		wantStatus int
		wantCode   string
		wantChat   *chatResp
	}{
		{
			name: "success",
			body: validBody,
			setup: func(service *mocks.MockLLMService) {
				service.EXPECT().
					CreateChat(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, chat *domain.CreateChat) (domain.Chat, error) {
						if chat.Model != "gpt-4o" {
							t.Errorf("got model %q, want %q", chat.Model, "gpt-4o")
						}

						if chat.Effort != domain.DefaultEffort {
							t.Errorf("got effort %q, want %q", chat.Effort, domain.DefaultEffort)
						}

						return domain.Chat{
							ID:     chatID,
							UserID: chat.UserID,
							Name:   chat.Prompt,
							Model:  chat.Model,
							Effort: chat.Effort,
						}, nil
					})
			},
			wantStatus: http.StatusCreated,
			wantChat: &chatResp{
				ChatID:   chatID,
				UserID:   testUserID,
				ChatName: "hello",
				Model:    "gpt-4o",
				Effort:   domain.DefaultEffort,
			},
		},
		{
			name: "custom effort",
			body: `{"prompt":"hello","model":"gpt-4o","effort":"high"}`,
			setup: func(service *mocks.MockLLMService) {
				service.EXPECT().
					CreateChat(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, chat *domain.CreateChat) (domain.Chat, error) {
						if chat.Effort != domain.EffortHigh {
							t.Errorf("got effort %q, want %q", chat.Effort, domain.EffortHigh)
						}

						return domain.Chat{
							ID:     chatID,
							UserID: chat.UserID,
							Name:   chat.Prompt,
							Model:  chat.Model,
							Effort: chat.Effort,
						}, nil
					})
			},
			wantStatus: http.StatusCreated,
			wantChat: &chatResp{
				ChatID:   chatID,
				UserID:   testUserID,
				ChatName: "hello",
				Model:    "gpt-4o",
				Effort:   domain.EffortHigh,
			},
		},
		{
			name:       "invalid request body",
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidRequestBody,
		},
		{
			name:       "missing model",
			body:       `{"prompt":"hello"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidRequestBody,
		},
		{
			name:       "invalid effort",
			body:       `{"prompt":"hello","model":"gpt-4o","effort":"turbo"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidRequestBody,
		},
		{
			name:       "malformed json",
			body:       `{"prompt":`,
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidRequestBody,
		},
		{
			name: "service error",
			body: validBody,
			setup: func(service *mocks.MockLLMService) {
				service.EXPECT().
					CreateChat(gomock.Any(), gomock.Any()).
					Return(domain.Chat{}, domain.NewAppError(
						domain.InternalError,
						"failed to create chat",
						errors.New("db error"),
					))
			},
			wantStatus: http.StatusInternalServerError,
			wantCode:   domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			service := mocks.NewMockLLMService(ctrl)
			if tt.setup != nil {
				tt.setup(service)
			}

			router := newTestRouter(service)

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/chat",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantCode != "" {
				assertErrorCode(t, rec.Body.Bytes(), tt.wantCode)
			}

			if tt.wantChat != nil {
				var got chatResp
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode response: %v", err)
				}

				if got != *tt.wantChat {
					t.Errorf("got chat %+v, want %+v", got, *tt.wantChat)
				}
			}
		})
	}
}

func TestHandler_updateChat(t *testing.T) {
	t.Parallel()

	var (
		chatID = uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
		userID = uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")
	)

	validBody := `{"name":"new name","model":"new model","effort":"low"}`

	tests := []struct {
		name       string
		path       string
		body       string
		setup      func(service *mocks.MockLLMService)
		wantStatus int
		wantCode   string
		wantChat   *chatResp
	}{
		{
			name: "success",
			path: "/api/v1/chat/" + chatID.String(),
			body: validBody,
			setup: func(service *mocks.MockLLMService) {
				service.EXPECT().
					UpdateChat(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, chat *domain.UpdateChat) (domain.Chat, error) {
						if chat.UserID != testUserID {
							t.Errorf("got user id %v, want %v", chat.UserID, testUserID)
						}

						return domain.Chat{
							ID:     chat.ID,
							UserID: userID,
							Name:   chat.Name,
							Model:  chat.Model,
							Effort: chat.Effort,
						}, nil
					})
			},
			wantStatus: http.StatusOK,
			wantChat: &chatResp{
				ChatID:   chatID,
				UserID:   userID,
				ChatName: "new name",
				Model:    "new model",
				Effort:   "low",
			},
		},
		{
			name:       "invalid chat id",
			path:       "/api/v1/chat/not-a-uuid",
			body:       validBody,
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidChatID,
		},
		{
			name:       "invalid request body",
			path:       "/api/v1/chat/" + chatID.String(),
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidRequestBody,
		},
		{
			name:       "missing model",
			path:       "/api/v1/chat/" + chatID.String(),
			body:       `{"name":"new name","effort":"low"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidRequestBody,
		},
		{
			name:       "invalid effort",
			path:       "/api/v1/chat/" + chatID.String(),
			body:       `{"name":"new name","model":"new model","effort":"turbo"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidRequestBody,
		},
		{
			name: "chat not found",
			path: "/api/v1/chat/" + chatID.String(),
			body: validBody,
			setup: func(service *mocks.MockLLMService) {
				service.EXPECT().
					UpdateChat(gomock.Any(), gomock.Any()).
					Return(domain.Chat{}, domain.NewAppError(
						domain.ChatNotFound,
						"chat not found",
						errors.New("no rows"),
					))
			},
			wantStatus: http.StatusNotFound,
			wantCode:   domain.ChatNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			service := mocks.NewMockLLMService(ctrl)
			if tt.setup != nil {
				tt.setup(service)
			}

			router := newTestRouter(service)

			req := httptest.NewRequest(http.MethodPatch, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantCode != "" {
				assertErrorCode(t, rec.Body.Bytes(), tt.wantCode)
			}

			if tt.wantChat != nil {
				var got chatResp
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode response: %v", err)
				}

				if got != *tt.wantChat {
					t.Errorf("got chat %+v, want %+v", got, *tt.wantChat)
				}
			}
		})
	}
}

func TestHandler_deleteChat(t *testing.T) {
	t.Parallel()

	chatID := uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")

	tests := []struct {
		name       string
		path       string
		setup      func(service *mocks.MockLLMService)
		wantStatus int
		wantCode   string
	}{
		{
			name: "success",
			path: "/api/v1/chat/" + chatID.String(),
			setup: func(service *mocks.MockLLMService) {
				service.EXPECT().
					DeleteChat(gomock.Any(), chatID, testUserID).
					Return(nil)
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "invalid chat id",
			path:       "/api/v1/chat/not-a-uuid",
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidChatID,
		},
		{
			name: "chat not found",
			path: "/api/v1/chat/" + chatID.String(),
			setup: func(service *mocks.MockLLMService) {
				service.EXPECT().
					DeleteChat(gomock.Any(), chatID, testUserID).
					Return(domain.NewAppError(
						domain.ChatNotFound,
						"chat not found",
						errors.New("no rows"),
					))
			},
			wantStatus: http.StatusNotFound,
			wantCode:   domain.ChatNotFound,
		},
		{
			name: "service error",
			path: "/api/v1/chat/" + chatID.String(),
			setup: func(service *mocks.MockLLMService) {
				service.EXPECT().
					DeleteChat(gomock.Any(), chatID, testUserID).
					Return(domain.NewAppError(
						domain.InternalError,
						"failed to delete chat",
						errors.New("db error"),
					))
			},
			wantStatus: http.StatusInternalServerError,
			wantCode:   domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			service := mocks.NewMockLLMService(ctrl)
			if tt.setup != nil {
				tt.setup(service)
			}

			router := newTestRouter(service)

			req := httptest.NewRequest(http.MethodDelete, tt.path, nil)

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantCode != "" {
				assertErrorCode(t, rec.Body.Bytes(), tt.wantCode)
			}

			if tt.wantStatus == http.StatusNoContent && rec.Body.Len() != 0 {
				t.Errorf("got non-empty body %q", rec.Body.String())
			}
		})
	}
}

func TestHandler_sendMessage(t *testing.T) {
	t.Parallel()

	chatID := uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")

	const validBody = `{"prompt":"hello","model":"gpt-4o"}`

	tests := []struct {
		name       string
		path       string
		body       string
		setup      func(service *mocks.MockLLMService)
		wantStatus int
		wantCode   string
	}{
		{
			name: "success",
			path: "/api/v1/chat/" + chatID.String() + "/messages",
			body: validBody,
			setup: func(service *mocks.MockLLMService) {
				service.EXPECT().
					PromptMessage(gomock.Any(), domain.PromptMessage{
						UserID: testUserID,
						ChatID: chatID,
						Prompt: "hello",
						Model:  "gpt-4o",
						Effort: domain.DefaultEffort,
					}).
					Return(nil)
			},
			wantStatus: http.StatusAccepted,
		},
		{
			name: "custom effort",
			path: "/api/v1/chat/" + chatID.String() + "/messages",
			body: `{"prompt":"hello","model":"gpt-4o","effort":"high"}`,
			setup: func(service *mocks.MockLLMService) {
				service.EXPECT().
					PromptMessage(gomock.Any(), domain.PromptMessage{
						UserID: testUserID,
						ChatID: chatID,
						Prompt: "hello",
						Model:  "gpt-4o",
						Effort: domain.EffortHigh,
					}).
					Return(nil)
			},
			wantStatus: http.StatusAccepted,
		},
		{
			name:       "invalid effort",
			path:       "/api/v1/chat/" + chatID.String() + "/messages",
			body:       `{"prompt":"hello","model":"gpt-4o","effort":"turbo"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidRequestBody,
		},
		{
			name:       "invalid chat id",
			path:       "/api/v1/chat/not-a-uuid/messages",
			body:       validBody,
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidChatID,
		},
		{
			name:       "invalid request body",
			path:       "/api/v1/chat/" + chatID.String() + "/messages",
			body:       `{"prompt":"hello"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidRequestBody,
		},
		{
			name: "service error",
			path: "/api/v1/chat/" + chatID.String() + "/messages",
			body: validBody,
			setup: func(service *mocks.MockLLMService) {
				service.EXPECT().
					PromptMessage(gomock.Any(), gomock.Any()).
					Return(domain.NewAppError(
						domain.InternalError,
						"failed to send prompt",
						errors.New("kafka error"),
					))
			},
			wantStatus: http.StatusInternalServerError,
			wantCode:   domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			service := mocks.NewMockLLMService(ctrl)
			if tt.setup != nil {
				tt.setup(service)
			}

			router := newTestRouter(service)

			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantCode != "" {
				assertErrorCode(t, rec.Body.Bytes(), tt.wantCode)
			}
		})
	}
}

func TestHandler_getMessages(t *testing.T) {
	t.Parallel()

	var (
		chatID    = uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
		createdAt = time.Date(2026, time.November, 21, 12, 0, 0, 0, time.UTC)
	)

	messages := []domain.Message{
		{
			ID:        uuid.MustParse("019a1b2c-3d4e-7f62-8a9b-0c1d2e3f4a5d"),
			ChatID:    chatID,
			Content:   "hello",
			Status:    "completed",
			CreatedAt: createdAt,
		},
		{
			ID:        uuid.MustParse("019a1b2c-3d4e-7f62-8a9b-0c1d2e3f4a5c"),
			ChatID:    chatID,
			Content:   "world",
			Status:    "pending",
			CreatedAt: createdAt,
		},
	}

	// toResponse converts domain messages to the expected response body.
	toResponse := func(items []domain.Message) *messagesResp {
		resp := &messagesResp{
			ChatID:   chatID,
			Messages: make([]messageResp, 0, len(items)),
		}

		for _, message := range items {
			resp.Messages = append(resp.Messages, messageResp{
				ID:        message.ID,
				Content:   message.Content,
				CreatedAt: message.CreatedAt,
			})
		}

		return resp
	}

	basePath := "/api/v1/chat/" + chatID.String() + "/messages"

	tests := []struct {
		name       string
		path       string
		wantLimit  int
		wantPage   int
		messages   []domain.Message
		serviceErr error
		wantStatus int
		wantCode   string
		wantResp   *messagesResp
	}{
		{
			name:       "success",
			path:       basePath + "?limit=2&page=1",
			wantLimit:  2,
			wantPage:   1,
			messages:   messages,
			wantStatus: http.StatusOK,
			wantResp:   toResponse(messages),
		},
		{
			name:       "second page",
			path:       basePath + "?limit=1&page=3",
			wantLimit:  1,
			wantPage:   3,
			messages:   nil,
			wantStatus: http.StatusOK,
			wantResp:   toResponse(nil),
		},
		{
			name:       "pagination is not set",
			path:       basePath,
			messages:   nil,
			wantStatus: http.StatusOK,
			wantResp:   toResponse(nil),
		},
		{
			name:       "invalid chat id",
			path:       "/api/v1/chat/not-a-uuid/messages",
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidChatID,
		},
		{
			name:       "invalid limit",
			path:       basePath + "?limit=101",
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidQueryParam,
		},
		{
			name:       "invalid page",
			path:       basePath + "?page=-1",
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidQueryParam,
		},
		{
			name: "service error",
			path: basePath,
			serviceErr: domain.NewAppError(
				domain.InternalError,
				"failed to get messages",
				errors.New("db error"),
			),
			wantStatus: http.StatusInternalServerError,
			wantCode:   domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			service := mocks.NewMockLLMService(ctrl)

			if tt.wantStatus != http.StatusBadRequest {
				service.EXPECT().
					GetMessages(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, params *domain.GetMessages) ([]domain.Message, error) {
						if params.UserID != testUserID {
							t.Errorf("got user id %v, want %v", params.UserID, testUserID)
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

						return tt.messages, tt.serviceErr
					})
			}

			router := newTestRouter(service)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantCode != "" {
				assertErrorCode(t, rec.Body.Bytes(), tt.wantCode)
				return
			}

			var got messagesResp
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			if !reflect.DeepEqual(got, *tt.wantResp) {
				t.Errorf("got response %+v, want %+v", got, *tt.wantResp)
			}

			if len(tt.wantResp.Messages) == 0 && !strings.Contains(rec.Body.String(), `"messages":[]`) {
				t.Error("empty messages should be encoded as an empty array")
			}
		})
	}
}

func TestHandler_getChats(t *testing.T) {
	t.Parallel()

	var (
		chatID = uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
	)

	chats := []domain.Chat{
		{
			ID:     chatID,
			UserID: testUserID,
			Name:   "first chat",
			Model:  "gpt-4o",
			Effort: domain.EffortHigh,
		},
	}

	tests := []struct {
		name       string
		path       string
		wantLimit  int
		wantPage   int
		chats      []domain.Chat
		serviceErr error
		wantStatus int
		wantCode   string
		wantResp   *chatsResp
	}{
		{
			name:       "success",
			path:       "/api/v1/chats?limit=2&page=1",
			wantLimit:  2,
			wantPage:   1,
			chats:      chats,
			wantStatus: http.StatusOK,
			wantResp: &chatsResp{
				Chats: []chatResp{{
					ChatID:   chatID,
					UserID:   testUserID,
					ChatName: "first chat",
					Model:    "gpt-4o",
					Effort:   domain.EffortHigh,
				}},
			},
		},
		{
			name:       "pagination is not set",
			path:       "/api/v1/chats",
			chats:      nil,
			wantStatus: http.StatusOK,
			wantResp:   &chatsResp{Chats: []chatResp{}},
		},
		{
			name:       "invalid limit",
			path:       "/api/v1/chats?limit=101",
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidQueryParam,
		},
		{
			name:       "invalid page",
			path:       "/api/v1/chats?page=-1",
			wantStatus: http.StatusBadRequest,
			wantCode:   domain.InvalidQueryParam,
		},
		{
			name: "service error",
			path: "/api/v1/chats",
			serviceErr: domain.NewAppError(
				domain.InternalError,
				"failed to get chats",
				errors.New("db error"),
			),
			wantStatus: http.StatusInternalServerError,
			wantCode:   domain.InternalError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			service := mocks.NewMockLLMService(ctrl)

			if tt.wantStatus != http.StatusBadRequest {
				service.EXPECT().
					GetChats(gomock.Any(), gomock.Any()).
					DoAndReturn(func(_ context.Context, params *domain.GetChats) ([]domain.Chat, error) {
						if params.UserID != testUserID {
							t.Errorf("got user id %v, want %v", params.UserID, testUserID)
						}

						if params.Limit != tt.wantLimit {
							t.Errorf("got limit %d, want %d", params.Limit, tt.wantLimit)
						}

						if params.Page != tt.wantPage {
							t.Errorf("got page %d, want %d", params.Page, tt.wantPage)
						}

						return tt.chats, tt.serviceErr
					})
			}

			router := newTestRouter(service)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.wantCode != "" {
				assertErrorCode(t, rec.Body.Bytes(), tt.wantCode)
				return
			}

			var got chatsResp
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			if !reflect.DeepEqual(got, *tt.wantResp) {
				t.Errorf("got response %+v, want %+v", got, *tt.wantResp)
			}

			if len(tt.wantResp.Chats) == 0 && !strings.Contains(rec.Body.String(), `"chats":[]`) {
				t.Error("empty chats should be encoded as an empty array")
			}
		})
	}
}
