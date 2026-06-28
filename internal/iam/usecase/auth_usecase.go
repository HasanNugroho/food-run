package usecase

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/yourusername/go-boilerplate/internal/iam/entity"
	"github.com/yourusername/go-boilerplate/internal/iam/repository"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
	"github.com/yourusername/go-boilerplate/internal/shared/middleware"
)

// DefaultRoleAssigner auto-assigns the default role to a newly registered user.
// Implemented by role.RoleUsecase.
type DefaultRoleAssigner interface {
	AssignDefaultRoleToUser(ctx context.Context, userID string) error
}

type AuthUsecase interface {
	Register(ctx context.Context, in entity.RegisterInput) (*entity.TokenPair, error)
	Login(ctx context.Context, in entity.LoginInput) (*entity.TokenPair, error)
	Logout(ctx context.Context, userID, jti string, remainingTTL time.Duration, refreshToken string) error
	RefreshToken(ctx context.Context, in entity.RefreshInput) (*entity.TokenPair, error)
	ForgotPassword(ctx context.Context, in entity.ForgotPasswordInput) (string, error)
	ResetPassword(ctx context.Context, in entity.ResetPasswordInput) error
}

type authUsecase struct {
	authRepo     repository.AuthRepository
	tokenRepo    repository.TokenRepository
	roleAssigner DefaultRoleAssigner // optional; nil-safe
	jwtSecret    string
	accessTTL    time.Duration
	refreshTTL   time.Duration
}

func NewAuthUsecase(
	authRepo repository.AuthRepository,
	tokenRepo repository.TokenRepository,
	roleAssigner DefaultRoleAssigner,
	jwtSecret string,
	accessTTL, refreshTTL time.Duration,
) AuthUsecase {
	return &authUsecase{
		authRepo:     authRepo,
		tokenRepo:    tokenRepo,
		roleAssigner: roleAssigner,
		jwtSecret:    jwtSecret,
		accessTTL:    accessTTL,
		refreshTTL:   refreshTTL,
	}
}

func (u *authUsecase) issueTokenPair(ctx context.Context, userID, role string) (*entity.TokenPair, error) {
	accessToken, err := middleware.GenerateToken(userID, role, u.jwtSecret, u.accessTTL)
	if err != nil {
		return nil, apperror.Internal("failed to generate access token", err)
	}

	refreshToken := uuid.New().String()
	if err := u.tokenRepo.StoreRefreshToken(ctx, userID, role, refreshToken, u.refreshTTL); err != nil {
		return nil, err
	}

	return &entity.TokenPair{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

func (u *authUsecase) Register(ctx context.Context, in entity.RegisterInput) (*entity.TokenPair, error) {
	existing, err := u.authRepo.FindByEmail(ctx, in.Email)
	if err == nil && existing != nil {
		return nil, apperror.AlreadyExists("email")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperror.Internal("failed to hash password", err)
	}

	userID, err := u.authRepo.CreateUser(ctx, in.Name, in.Email, string(hashed), "user")
	if err != nil {
		return nil, err
	}

	if u.roleAssigner != nil {
		if assignErr := u.roleAssigner.AssignDefaultRoleToUser(ctx, userID); assignErr != nil {
			log.Printf("warn: failed to assign default role to user %s: %v", userID, assignErr)
		}
	}

	return u.issueTokenPair(ctx, userID, "user")
}

func (u *authUsecase) Login(ctx context.Context, in entity.LoginInput) (*entity.TokenPair, error) {
	user, err := u.authRepo.FindByEmail(ctx, in.Email)
	if err != nil {
		return nil, apperror.Unauthorized("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(in.Password)); err != nil {
		return nil, apperror.Unauthorized("invalid email or password")
	}

	return u.issueTokenPair(ctx, user.ID, user.Role)
}

func (u *authUsecase) Logout(ctx context.Context, userID, jti string, remainingTTL time.Duration, refreshToken string) error {
	if err := u.tokenRepo.BlacklistToken(ctx, jti, remainingTTL); err != nil {
		return err
	}
	if refreshToken != "" {
		return u.tokenRepo.DeleteRefreshToken(ctx, userID, refreshToken)
	}
	return nil
}

func (u *authUsecase) RefreshToken(ctx context.Context, in entity.RefreshInput) (*entity.TokenPair, error) {
	userID, role, err := u.tokenRepo.GetRefreshToken(ctx, in.RefreshToken)
	if err != nil {
		return nil, err
	}

	if err := u.tokenRepo.DeleteRefreshToken(ctx, userID, in.RefreshToken); err != nil {
		return nil, err
	}

	return u.issueTokenPair(ctx, userID, role)
}

func (u *authUsecase) ForgotPassword(ctx context.Context, in entity.ForgotPasswordInput) (string, error) {
	user, err := u.authRepo.FindByEmail(ctx, in.Email)
	if err != nil {
		return "", nil // silent: prevent user enumeration
	}

	resetToken := uuid.New().String()
	if err := u.tokenRepo.StoreResetToken(ctx, user.ID, resetToken, time.Hour); err != nil {
		return "", err
	}

	// In production: send via email. Returning token for boilerplate purposes.
	return resetToken, nil
}

func (u *authUsecase) ResetPassword(ctx context.Context, in entity.ResetPasswordInput) error {
	userID, err := u.tokenRepo.GetResetToken(ctx, in.Token)
	if err != nil {
		return err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return apperror.Internal("failed to hash password", err)
	}

	if err := u.authRepo.UpdatePassword(ctx, userID, string(hashed)); err != nil {
		return err
	}

	_ = u.tokenRepo.DeleteResetToken(ctx, in.Token)
	_ = u.tokenRepo.InvalidateAllUserSessions(ctx, userID)

	return nil
}
