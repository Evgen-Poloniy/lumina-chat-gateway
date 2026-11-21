package v1

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
	gin.SetMode(gin.TestMode)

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
						return domain.Chat{
							ID:     chatID,
							UserID: chat.UserID,
							Name:   chat.Prompt,
							Model:  chat.Model,
						}, nil
					})
			},
			wantStatus: http.StatusCreated,
			wantChat: &chatResp{
				ChatID:   chatID,
				UserID:   testUserID,
				ChatName: "hello",
				Model:    "gpt-4o",
			},
		},
		{
			name:       "invalid request body",
			body:       `{}`,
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
	var (
		chatID = uuid.MustParse("019a1b2c-3d4e-7f60-8a9b-0c1d2e3f4a5b")
		userID = uuid.MustParse("019a1b2c-3d4e-7f61-9a0b-1c2d3e4f5a6b")
	)

	validBody := `{"name":"new name","model":"new model"}`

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
						return domain.Chat{
							ID:     chat.ID,
							UserID: userID,
							Name:   chat.Name,
							Model:  chat.Model,
						}, nil
					})
			},
			wantStatus: http.StatusOK,
			wantChat: &chatResp{
				ChatID:   chatID,
				UserID:   userID,
				ChatName: "new name",
				Model:    "new model",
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
			body:       `{"model":"new model"}`,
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
					DeleteChat(gomock.Any(), chatID).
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
					DeleteChat(gomock.Any(), chatID).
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
					DeleteChat(gomock.Any(), chatID).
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
					}).
					Return(nil)
			},
			wantStatus: http.StatusAccepted,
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
