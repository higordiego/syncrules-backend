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
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	googleoauth2 "google.golang.org/api/oauth2/v2"
	googleapi "google.golang.org/api/option"
)

// AuthService handles authentication operations
type AuthService struct {
	userRepo     repository.UserRepository
	accountRepo  repository.AccountRepository
	inviteSvc    *InviteService
	config       *config.Config
	oauth2Config *oauth2.Config
}

// NewAuthService creates a new auth service
func NewAuthService(userRepo repository.UserRepository, accountRepo repository.AccountRepository, inviteSvc *InviteService, cfg *config.Config) *AuthService {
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
		accountRepo:  accountRepo,
		inviteSvc:    inviteSvc,
		config:       cfg,
		oauth2Config: oauth2Config,
	}
}

func (s *AuthService) validateRefreshToken(tokenString string) (uuid.UUID, error) {
	if tokenString == "" {
		return uuid.Nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Refresh token is required")
	}

	token, err := jwt.ParseWithClaims(tokenString, &domain.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.JWTRefreshSecret), nil
	})

	if err != nil {
		return uuid.Nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid refresh token").WithError(err)
	}

	claims, ok := token.Claims.(*domain.JWTClaims)
	if !ok || !token.Valid {
		return uuid.Nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid refresh token claims")
	}

	// Fallback to legacy
	if claims.UserID == uuid.Nil {
		if claims.LegacyUserID != uuid.Nil {
			claims.UserID = claims.LegacyUserID
		} else {
			return uuid.Nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid refresh token: missing user ID")
		}
	}

	return claims.UserID, nil
}

// GoogleOAuthRequest represents a Google OAuth request
type GoogleOAuthRequest struct {
	Code        string `json:"code"`
	RedirectURI string `json:"redirectUri,omitempty"` // Redirect URI usado pelo frontend
}

// GoogleOAuthResponse represents a Google OAuth response
type GoogleOAuthResponse struct {
	Token        string       `json:"token"`
	RefreshToken string       `json:"refreshToken"`
	User         *domain.User `json:"user"`
}

// AuthenticateWithGoogle authenticates a user with Google OAuth
func (s *AuthService) AuthenticateWithGoogle(ctx context.Context, code string, redirectURI string) (*GoogleOAuthResponse, error) {
	ctx, span := observability.StartSpan(ctx, "auth.authenticate_google")
	defer span.End()

	if s.oauth2Config == nil {
		err := domain.NewAppError(domain.ErrCodeGoogleAuthFailed, "Google OAuth not configured")
		observability.RecordSpanError(ctx, err)
		return nil, err
	}

	// Use redirect URI from request if provided, otherwise use configured one
	// This ensures compatibility with dynamic redirect URIs from frontend
	oauthConfig := *s.oauth2Config
	if redirectURI != "" {
		oauthConfig.RedirectURL = redirectURI
	}

	// Exchange code for token with timeout
	span.AddEvent("exchanging_code_for_token")
	token, err := oauthConfig.Exchange(ctx, code)
	if err != nil {
		observability.RecordSpanError(ctx, err)
		return nil, domain.NewAppError(domain.ErrCodeGoogleAuthFailed, "Failed to exchange authorization code").WithError(err)
	}
	span.AddEvent("token_exchanged")

	// Get user info from Google with timeout
	span.AddEvent("fetching_user_info")
	client := oauthConfig.Client(ctx, token)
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
		span.AddEvent("new_user_created")

		// Verificar convites pendentes e aceitar automaticamente
		if s.inviteSvc != nil {
			pendingInvites, err := s.inviteSvc.GetPendingInvitesByEmail(ctx, userInfo.Email)
			if err == nil {
				for _, invite := range pendingInvites {
					// Aceitar convite automaticamente
					if err := s.inviteSvc.AcceptInvite(ctx, invite.ID, user.ID); err != nil {
						observability.Logger.Warn("Failed to accept pending invite",
							zap.String("invite_id", invite.ID.String()),
							zap.Error(err))
					} else {
						span.AddEvent("pending_invite_accepted")
						observability.AddSpanAttributes(ctx, attribute.String("invite_id", invite.ID.String()))
					}
				}
			}
		}
	} else {
		// Update user info
		user.Name = userInfo.Name
		user.Picture = userInfo.Picture
		if err := s.userRepo.Update(ctx, user); err != nil {
			return nil, domain.NewAppError(domain.ErrCodeInternal, "Failed to update user").WithError(err)
		}
		span.AddEvent("user_info_updated")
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
	token, err := jwt.ParseWithClaims(tokenString, &domain.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.JWTSecret), nil
	})

	if err != nil {
		return uuid.Nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid token").WithError(err)
	}

	claims, ok := token.Claims.(*domain.JWTClaims)
	if !ok || !token.Valid {
		return uuid.Nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid token claims")
	}

	// Fallback to legacy
	if claims.UserID == uuid.Nil {
		if claims.LegacyUserID != uuid.Nil {
			claims.UserID = claims.LegacyUserID
		} else {
			return uuid.Nil, domain.NewAppError(domain.ErrCodeAuthInvalid, "Invalid token: missing user ID")
		}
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

	// Fetch user's accounts to pick a default one (e.g. most recently created)
	// We need context here, but this method signature doesn't have it.
	// We'll create a background context or use TODO since this is often called from async/background
	// A better refactor would be to pass context to generateAccessToken
	ctx := context.Background()
	accounts, err := s.accountRepo.GetByUserID(ctx, user.ID)

	var accountID string
	if err == nil && len(accounts) > 0 {
		// Use the most recent account
		accountID = accounts[0].ID.String()
	}

	claims := &domain.JWTClaims{
		UserID:    user.ID,
		AccountID: accountID,
		Email:     user.Email,
		Plan:      user.Plan,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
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
	claims := &domain.JWTClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWTRefreshSecret))
}
