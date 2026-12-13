package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"resepku/internal/model"
	"resepku/internal/repository"
)

const (
	defaultJWTExpiresHours = 24
	minPasswordLength      = 6
	maxPasswordBytes       = 72
	maxUserNameLength      = 100
	maxUserEmailLength     = 150
)

// AuthService defines authentication business operations.
type AuthService interface {
	Register(ctx context.Context, req model.RegisterRequest) (*model.UserResponse, error)
	Login(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error)
}

type authService struct {
	userRepo  repository.UserRepository
	jwtSecret string
	tokenTTL  time.Duration
}

// NewAuthService creates an AuthService configured with the repository and JWT settings.
func NewAuthService(userRepo repository.UserRepository, jwtSecret string, jwtExpiresHours int) AuthService {
	if jwtExpiresHours <= 0 {
		jwtExpiresHours = defaultJWTExpiresHours
	}
	return &authService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		tokenTTL:  time.Duration(jwtExpiresHours) * time.Hour,
	}
}

// Register validates user input, enforces unique email, hashes the password, and stores the user.
func (s *authService) Register(ctx context.Context, req model.RegisterRequest) (*model.UserResponse, error) {
	name := strings.TrimSpace(req.Name)
	email := normalizeEmail(req.Email)

	if validationErrs := validateRegisterInput(name, email, req.Password); len(validationErrs) > 0 {
		return nil, ValidationError(validationErrs...)
	}

	existingUser, err := s.userRepo.FindByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, ConflictError("email already registered")
	}
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("check existing user email: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &model.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, ConflictError("email already registered")
		}
		return nil, fmt.Errorf("create user: %w", err)
	}

	res := user.ToResponse()
	return &res, nil
}

// Login verifies credentials with bcrypt and issues a signed JWT valid for the configured duration.
func (s *authService) Login(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error) {
	email := normalizeEmail(req.Email)

	if validationErrs := validateLoginInput(email, req.Password); len(validationErrs) > 0 {
		return nil, ValidationError(validationErrs...)
	}

	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, UnauthorizedError("invalid email or password")
		}
		return nil, fmt.Errorf("find user for login: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) ||
			errors.Is(err, bcrypt.ErrHashTooShort) ||
			errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return nil, UnauthorizedError("invalid email or password")
		}
		return nil, fmt.Errorf("compare password: %w", err)
	}

	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("generate jwt token: %w", err)
	}

	return &model.LoginResponse{
		Token: token,
		User:  user.ToResponse(),
	}, nil
}

func (s *authService) generateToken(userID int64) (string, error) {
	now := time.Now()
	claims := model.JWTClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func normalizeEmail(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}

func validateRegisterInput(name, email, password string) []string {
	var errs []string

	if name == "" {
		errs = append(errs, "name is required")
	} else if utf8.RuneCountInString(name) > maxUserNameLength {
		errs = append(errs, fmt.Sprintf("name must be at most %d characters", maxUserNameLength))
	}

	errs = append(errs, validateEmailField(email)...)

	if strings.TrimSpace(password) == "" {
		errs = append(errs, "password is required")
	} else {
		if utf8.RuneCountInString(password) < minPasswordLength {
			errs = append(errs, fmt.Sprintf("password must be at least %d characters", minPasswordLength))
		}
		if len([]byte(password)) > maxPasswordBytes {
			errs = append(errs, fmt.Sprintf("password must be at most %d bytes", maxPasswordBytes))
		}
	}

	return errs
}

func validateLoginInput(email, password string) []string {
	var errs []string

	errs = append(errs, validateEmailField(email)...)

	if password == "" {
		errs = append(errs, "password is required")
	}

	return errs
}

func validateEmailField(email string) []string {
	if email == "" {
		return []string{"email is required"}
	}
	if utf8.RuneCountInString(email) > maxUserEmailLength {
		return []string{fmt.Sprintf("email must be at most %d characters", maxUserEmailLength)}
	}
	if !isValidEmail(email) {
		return []string{"email must be a valid email address"}
	}
	return nil
}

func isValidEmail(email string) bool {
	if strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return false
	}
	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 {
		return false
	}
	domain := email[at+1:]
	return strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}
