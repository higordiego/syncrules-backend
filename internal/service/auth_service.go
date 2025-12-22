package service

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/config"
	"github.com/syncrules/backend/internal/domain"
	"github.com/syncrules/backend/internal/observability"
	"github.com/syncrules/backend/internal/repository"
	"go.opentelemetry.io/otel/attribute"
	"golang.org/x/oauth2"
	googleoauth2 "google.golang.org/api/oauth2/v2"
	googleapi "google.golang.org/api/option"
)

// AuthService handles authentication operations
type AuthService struct {
	userRepo     repository.UserRepository
	config       *config.Config
	oauth2Config *oauth2.Config
}

// NewAuthService creates a new auth service
func NewAuthService(userRepo repository.UserRepository, cfg *config.Config) *AuthService {
	var oauth2Config *oauth2.Config

	// Only create OAuth config if credentials are provided
	if cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "" {
		oauth2Config = &oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cfg.GoogleRedirectURL,
			Scopes:       []string{"openid", "profile", "email"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://accounts.google.com/o/oauth2/auth",
				TokenURL: "https://oauth2.googleapis.com/token",
			},
		}
	}

	return &AuthService{
		userRepo:     userRepo,
		config:       cfg,
		oauth2Config: oauth2Config,
	}
}

// JWTClaims represents JWT token claims
type JWTClaims struct {
	UserID uuid.UUID   `json:"userId"`
	Email  string      `json:"email"`
	Plan   domain.Plan `json:"plan"`
	jwt.RegisteredClaims
}

// GoogleOAuthRequest represents a Google OAuth request
type GoogleOAuthRequest struct {
	Code string `json:"code"`
}

// GoogleOAuthResponse represents a Google OAuth response
type GoogleOAuthResponse struct {
	Token        string       `json:"token"`
	RefreshToken string       `json:"refreshToken"`
	User         *domain.User `json:"user"`
}

// AuthenticateWithGoogle authenticates a user with Google OAuth
func (s *AuthService) AuthenticateWithGoogle(ctx context.Context, code string) (*GoogleOAuthResponse, error) {
	ctx, span := observability.StartSpan(ctx, "auth.authenticate_google")
	defer span.End()

	if s.oauth2Config == nil {
		err := domain.NewAppError(domain.ErrCodeGoogleAuthFailed, "Google OAuth not configured")
		observability.RecordSpanError(ctx, err)
		return nil, err
	}

	// Exchange code for token with timeout
	span.AddEvent("exchanging_code_for_token")
	token, err := s.oauth2Config.Exchange(ctx, code)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		return nil, domain.NewAppError(domain.ErrCodeGoogleAuthFailed, "Failed to exchange authorization code").WithError(err)
	}
	span.AddEvent("token_exchanged")

	// Get user info from Google with timeout
	span.AddEvent("fetching_user_info")
	client := s.oauth2Config.Client(ctx, token)
	oauth2Service, err := googleoauth2.NewService(ctx, googleapi.WithHTTPClient(client))
	if err != nil {
		observability.RecordSpanError(ctx, err)
		return nil, domain.NewAppError(domain.ErrCodeGoogleAuthFailed, "Failed to create OAuth2 service").WithError(err)
	}

	// Context is propagated to the API call
	userInfo, err := oauth2Service.Userinfo.Get().Context(ctx).Do()
	if err != nil {
		observability.RecordSpanError(ctx, err)
		return nil, domain.NewAppError(domain.ErrCodeGoogleAuthFailed, "Failed to get user info").WithError(err)
	}
	span.AddEvent("user_info_fetched")

	observability.AddSpanAttributes(ctx,
		attribute.String("google.user_id", userInfo.Id),
		attribute.String("google.email", userInfo.Email),
	)

	// Check if user exists
	user, err := s.userRepo.GetByGoogleID(ctx, userInfo.Id)
	if err != nil {
		// User doesn't exist, create new user
		user = &domain.User{
			ID:       uuid.New(),
			Email:    userInfo.Email,
			Name:     userInfo.Name,
			Picture:  userInfo.Picture,
			Plan:     domain.GetDefaultPlan(),
			GoogleID: userInfo.Id,
		}
		if err := s.userRepo.Create(ctx, user); err != nil {
			return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to create user").WithError(err)
		}
	} else {
		// Update user info
		user.Name = userInfo.Name
		user.Picture = userInfo.Picture
		if err := s.userRepo.Update(ctx, user); err != nil {
			return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update user").WithError(err)
		}
	}

	// Generate JWT tokens
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to generate access token").WithError(err)
	}

	refreshToken, err := s.generateRefreshToken(user.ID)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to generate refresh token").WithError(err)
	}

	return &GoogleOAuthResponse{
		Token:        accessToken,
		RefreshToken: refreshToken,
		User:         user,
	}, nil
}

// ValidateToken validates a JWT token and returns the user ID
func (s *AuthService) ValidateToken(tokenString string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.JWTSecret), nil
	})

	if err != nil {
		return uuid.Nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid token").WithError(err)
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return uuid.Nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid token claims")
	}

	return claims.UserID, nil
}

// RefreshToken refreshes an access token using a refresh token
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (string, string, error) {
	// Validate refresh token
	userID, err := s.validateRefreshToken(refreshToken)
	if err != nil {
		return "", "", err
	}

	// Get user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return "", "", domain.NewAppError(domain.ErrCodeAuthInvalid, "User not found").WithError(err)
	}

	// Generate new tokens
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return "", "", err
	}

	newRefreshToken, err := s.generateRefreshToken(user.ID)
	if err != nil {
		return "", "", err
	}

	return accessToken, newRefreshToken, nil
}

// GetUserByID gets a user by ID
func (s *AuthService) GetUserByID(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

func (s *AuthService) generateAccessToken(user *domain.User) (string, error) {
	expirationTime := time.Now().Add(time.Duration(s.config.JWTExpiration) * time.Minute)
	claims := &JWTClaims{
		UserID: user.ID,
		Email:  user.Email,
		Plan:   user.Plan,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWTSecret))
}

func (s *AuthService) generateRefreshToken(userID uuid.UUID) (string, error) {
	// Store refresh token hash in database (simplified - in production use Redis)
	// For now, we'll encode userID and expiration in the token
	expirationTime := time.Now().Add(time.Duration(s.config.JWTRefreshExpiration) * time.Duration(24) * time.Hour)
	claims := &JWTClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWTRefreshSecret))
}

func (s *AuthService) validateRefreshToken(tokenString string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.JWTRefreshSecret), nil
	})

	if err != nil {
		return uuid.Nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid refresh token").WithError(err)
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return uuid.Nil, domain.NewAppError(domain.ErrCodeAuthExpired, "Refresh token expired")
	}

	return claims.UserID, nil
}
