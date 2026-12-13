package service

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"resepku/internal/model"
	"resepku/internal/repository"
)

type mockUserRepo struct {
	usersByEmail map[string]*model.User
	nextID       int64
	createErr    error
	findErr      error
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		usersByEmail: make(map[string]*model.User),
		nextID:       1,
	}
}

func (m *mockUserRepo) Create(_ context.Context, user *model.User) error {
	if m.createErr != nil {
		return m.createErr
	}
	if _, exists := m.usersByEmail[user.Email]; exists {
		return repository.ErrDuplicate
	}
	user.ID = m.nextID
	m.nextID++
	user.CreatedAt = time.Now().UTC()
	copied := *user
	m.usersByEmail[user.Email] = &copied
	return nil
}

func (m *mockUserRepo) FindByEmail(_ context.Context, email string) (*model.User, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	u, ok := m.usersByEmail[email]
	if !ok {
		return nil, repository.ErrNotFound
	}
	copied := *u
	return &copied, nil
}

func TestAuthService_Register_Success(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewAuthService(repo, "test-secret", 24)

	res, err := svc.Register(context.Background(), model.RegisterRequest{
		Name:     "  Budi Santoso  ",
		Email:    "  Budi@Mail.COM ",
		Password: "rahasia123",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if res.ID != 1 {
		t.Fatalf("expected ID 1, got %d", res.ID)
	}
	if res.Name != "Budi Santoso" {
		t.Fatalf("expected trimmed name, got %q", res.Name)
	}
	if res.Email != "budi@mail.com" {
		t.Fatalf("expected normalized email, got %q", res.Email)
	}

	stored, err := repo.FindByEmail(context.Background(), "budi@mail.com")
	if err != nil {
		t.Fatalf("expected user stored in repo, got %v", err)
	}
	if stored.Password == "rahasia123" {
		t.Fatal("expected password to be hashed, not plaintext")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.Password), []byte("rahasia123")); err != nil {
		t.Fatalf("stored hash does not verify original password: %v", err)
	}
}

func TestAuthService_Register_ValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		req  model.RegisterRequest
	}{
		{
			name: "all empty",
			req:  model.RegisterRequest{},
		},
		{
			name: "invalid email without dot",
			req: model.RegisterRequest{
				Name:     "Budi",
				Email:    "budi@invalid",
				Password: "rahasia123",
			},
		},
		{
			name: "display name in email",
			req: model.RegisterRequest{
				Name:     "Budi",
				Email:    "Budi <budi@mail.com>",
				Password: "rahasia123",
			},
		},
		{
			name: "short password",
			req: model.RegisterRequest{
				Name:     "Budi",
				Email:    "budi@mail.com",
				Password: "12345",
			},
		},
		{
			name: "password exceeds 72 bytes",
			req: model.RegisterRequest{
				Name:     "Budi",
				Email:    "budi@mail.com",
				Password: strings.Repeat("a", 73),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewAuthService(newMockUserRepo(), "test-secret", 24)
			_, err := svc.Register(context.Background(), tc.req)
			var appErr *AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("expected *AppError, got %T (%v)", err, err)
			}
			if appErr.StatusCode != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", appErr.StatusCode)
			}
			if len(appErr.Errors) == 0 {
				t.Fatal("expected non-empty validation errors list")
			}
		})
	}
}

func TestAuthService_Register_DuplicateEmail(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewAuthService(repo, "test-secret", 24)

	_, err := svc.Register(context.Background(), model.RegisterRequest{
		Name:     "Budi",
		Email:    "budi@mail.com",
		Password: "rahasia123",
	})
	if err != nil {
		t.Fatalf("setup register failed: %v", err)
	}

	_, err = svc.Register(context.Background(), model.RegisterRequest{
		Name:     "Budi 2",
		Email:    "BUDI@mail.com",
		Password: "rahasia123",
	})
	var appErr *AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected *AppError, got %T (%v)", err, err)
	}
	if appErr.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 Conflict, got %d", appErr.StatusCode)
	}
}

func TestAuthService_Login_SuccessAndJWTClaims(t *testing.T) {
	repo := newMockUserRepo()
	const secret = "super-secret-jwt-key"
	svc := NewAuthService(repo, secret, 24)

	registered, err := svc.Register(context.Background(), model.RegisterRequest{
		Name:     "Budi",
		Email:    "budi@mail.com",
		Password: "rahasia123",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	loginRes, err := svc.Login(context.Background(), model.LoginRequest{
		Email:    "BUDI@mail.com",
		Password: "rahasia123",
	})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if loginRes.Token == "" {
		t.Fatal("expected non-empty JWT token")
	}
	if loginRes.User.ID != registered.ID || loginRes.User.Email != registered.Email {
		t.Fatalf("unexpected user in login response: %+v", loginRes.User)
	}

	claims := &model.JWTClaims{}
	token, err := jwt.ParseWithClaims(loginRes.Token, claims, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		t.Fatalf("expected valid JWT, got err=%v", err)
	}
	if claims.UserID != registered.ID {
		t.Fatalf("expected user_id %d, got %d", registered.ID, claims.UserID)
	}
	if claims.ExpiresAt == nil || claims.IssuedAt == nil {
		t.Fatal("expected IssuedAt and ExpiresAt claims")
	}
	ttl := claims.ExpiresAt.Time.Sub(claims.IssuedAt.Time)
	if ttl != 24*time.Hour {
		t.Fatalf("expected 24h TTL, got %v", ttl)
	}
}

func TestAuthService_Login_InvalidCredentials(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewAuthService(repo, "secret", 24)

	_, err := svc.Register(context.Background(), model.RegisterRequest{
		Name:     "Budi",
		Email:    "budi@mail.com",
		Password: "rahasia123",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	cases := []struct {
		name string
		req  model.LoginRequest
	}{
		{
			name: "unknown email",
			req: model.LoginRequest{
				Email:    "other@mail.com",
				Password: "rahasia123",
			},
		},
		{
			name: "wrong password",
			req: model.LoginRequest{
				Email:    "budi@mail.com",
				Password: "wrong-password",
			},
		},
		{
			name: "overly long password",
			req: model.LoginRequest{
				Email:    "budi@mail.com",
				Password: strings.Repeat("x", 80),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Login(context.Background(), tc.req)
			var appErr *AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("expected *AppError, got %T (%v)", err, err)
			}
			if appErr.StatusCode != http.StatusUnauthorized {
				t.Fatalf("expected 401 Unauthorized, got %d", appErr.StatusCode)
			}
		})
	}
}
