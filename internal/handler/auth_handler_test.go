package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"resepku/internal/model"
	"resepku/internal/service"
)

type mockAuthService struct {
	registerFn func(ctx context.Context, req model.RegisterRequest) (*model.UserResponse, error)
	loginFn    func(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error)
}

func (m *mockAuthService) Register(ctx context.Context, req model.RegisterRequest) (*model.UserResponse, error) {
	return m.registerFn(ctx, req)
}

func (m *mockAuthService) Login(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error) {
	return m.loginFn(ctx, req)
}

func TestAuthHandler_Register(t *testing.T) {
	t.Run("success returns 201 without password", func(t *testing.T) {
		h := NewAuthHandler(&mockAuthService{
			registerFn: func(_ context.Context, req model.RegisterRequest) (*model.UserResponse, error) {
				return &model.UserResponse{
					ID:        1,
					Name:      req.Name,
					Email:     req.Email,
					CreatedAt: time.Unix(1700000000, 0).UTC(),
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":"Budi","email":"budi@mail.com","password":"rahasia123"}`))
		rec := httptest.NewRecorder()
		h.Register(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d (%s)", rec.Code, rec.Body.String())
		}

		if strings.Contains(rec.Body.String(), `"password"`) {
			t.Fatalf("response must never expose password: %s", rec.Body.String())
		}

		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if body["success"] != true {
			t.Fatalf("expected success=true, got %v", body["success"])
		}
	})

	t.Run("invalid json returns 400", func(t *testing.T) {
		h := NewAuthHandler(&mockAuthService{})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":`))
		rec := httptest.NewRecorder()

		h.Register(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("conflict returns 409", func(t *testing.T) {
		h := NewAuthHandler(&mockAuthService{
			registerFn: func(_ context.Context, _ model.RegisterRequest) (*model.UserResponse, error) {
				return nil, service.ConflictError("email already registered")
			},
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":"Budi","email":"budi@mail.com","password":"rahasia123"}`))
		rec := httptest.NewRecorder()

		h.Register(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("expected 409, got %d", rec.Code)
		}
	})

	t.Run("unexpected error hides internal details", func(t *testing.T) {
		h := NewAuthHandler(&mockAuthService{
			registerFn: func(_ context.Context, _ model.RegisterRequest) (*model.UserResponse, error) {
				return nil, errors.New("mysql dial tcp 127.0.0.1:3306 connection refused")
			},
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":"Budi","email":"budi@mail.com","password":"rahasia123"}`))
		rec := httptest.NewRecorder()

		h.Register(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "mysql") {
			t.Fatalf("500 response leaked internal error details: %s", rec.Body.String())
		}
	})
}

func TestAuthHandler_Login(t *testing.T) {
	t.Run("success returns 200 with token", func(t *testing.T) {
		h := NewAuthHandler(&mockAuthService{
			loginFn: func(_ context.Context, req model.LoginRequest) (*model.LoginResponse, error) {
				return &model.LoginResponse{
					Token: "jwt-token-value",
					User: model.UserResponse{
						ID:    1,
						Name:  "Budi",
						Email: req.Email,
					},
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"budi@mail.com","password":"rahasia123"}`))
		rec := httptest.NewRecorder()
		h.Login(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}

		var body struct {
			Success bool `json:"success"`
			Data    struct {
				Token string `json:"token"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if !body.Success || body.Data.Token != "jwt-token-value" {
			t.Fatalf("unexpected response payload: %+v", body)
		}
	})

	t.Run("unauthorized returns 401", func(t *testing.T) {
		h := NewAuthHandler(&mockAuthService{
			loginFn: func(_ context.Context, _ model.LoginRequest) (*model.LoginResponse, error) {
				return nil, service.UnauthorizedError("invalid email or password")
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"budi@mail.com","password":"wrong"}`))
		rec := httptest.NewRecorder()
		h.Login(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})
}
