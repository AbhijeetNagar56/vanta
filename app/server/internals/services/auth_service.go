package services

import (
	"errors"
	"fmt"
	"strings"

	"jet/internals/config"
	"jet/internals/models"
	"jet/internals/repositories"
	"jet/pkg/auth"

	"github.com/google/uuid"
)

type AuthService interface {
	Register(req models.RegisterRequest) (*models.AuthResponse, error)
	Login(req models.LoginRequest) (*models.AuthResponse, error)
	GetMe(userID uuid.UUID) (*models.UserResponse, error)
}

type authService struct {
	userRepo    repositories.UserRepository
	profileRepo repositories.ProfileRepository
	cfg         *config.Config
}

func NewAuthService(userRepo repositories.UserRepository, profileRepo repositories.ProfileRepository, cfg *config.Config) AuthService {
	return &authService{
		userRepo:    userRepo,
		profileRepo: profileRepo,
		cfg:         cfg,
	}
}

func (s *authService) Register(req models.RegisterRequest) (*models.AuthResponse, error) {
	cleanEmail := strings.ToLower(strings.TrimSpace(req.Email))
	cleanUsername := strings.ToLower(strings.TrimSpace(req.Username))

	exists, err := s.userRepo.ExistsByEmail(cleanEmail)
	if err != nil {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}
	if exists {
		return nil, errors.New("email is already registered")
	}

	usernameExists, err := s.profileRepo.ExistsByUsername(cleanUsername)
	if err != nil {
		return nil, fmt.Errorf("failed to check username: %w", err)
	}
	if usernameExists {
		return nil, errors.New("username is already taken")
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := models.User{
		Email:        cleanEmail,
		PasswordHash: hash,
	}
	if err := s.userRepo.Create(&user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	profile := models.Profile{
		UserID:   user.ID,
		Username: cleanUsername,
		FullName: strings.TrimSpace(req.FullName),
	}
	if err := s.profileRepo.Create(&profile); err != nil {
		return nil, fmt.Errorf("failed to create profile: %w", err)
	}

	token, err := auth.GenerateToken(user.ID.String(), user.Email, profile.Username, s.cfg.JWTSecret, s.cfg.JWTExpiryHours)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	profileResp := &models.ProfileResponse{
		ID:          profile.ID,
		UserID:      profile.UserID,
		Username:    profile.Username,
		FullName:    profile.FullName,
		Bio:         profile.Bio,
		AvatarURL:   profile.AvatarURL,
		Location:    profile.Location,
		Website:     profile.Website,
		SocialLinks: []models.SocialLinkDTO{},
		CreatedAt:   profile.CreatedAt,
		UpdatedAt:   profile.UpdatedAt,
	}

	return &models.AuthResponse{
		Token: token,
		User: models.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			Profile:   profileResp,
			CreatedAt: user.CreatedAt,
		},
	}, nil
}

func (s *authService) Login(req models.LoginRequest) (*models.AuthResponse, error) {
	cleanEmail := strings.ToLower(strings.TrimSpace(req.Email))

	user, err := s.userRepo.FindByEmail(cleanEmail)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	if user == nil {
		return nil, errors.New("invalid email or password")
	}

	if err := auth.CheckPassword(user.PasswordHash, req.Password); err != nil {
		return nil, errors.New("invalid email or password")
	}

	profile, err := s.profileRepo.FindByUserID(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to load profile: %w", err)
	}

	username := ""
	var profileResp *models.ProfileResponse
	if profile != nil {
		username = profile.Username
		socials, _ := s.profileRepo.GetSocialLinks(user.ID)
		dtoSocials := make([]models.SocialLinkDTO, 0, len(socials))
		for _, sl := range socials {
			dtoSocials = append(dtoSocials, models.SocialLinkDTO{
				Platform: sl.Platform,
				URL:      sl.URL,
			})
		}

		profileResp = &models.ProfileResponse{
			ID:          profile.ID,
			UserID:      profile.UserID,
			Username:    profile.Username,
			FullName:    profile.FullName,
			Bio:         profile.Bio,
			AvatarURL:   profile.AvatarURL,
			Location:    profile.Location,
			Website:     profile.Website,
			SocialLinks: dtoSocials,
			CreatedAt:   profile.CreatedAt,
			UpdatedAt:   profile.UpdatedAt,
		}
	}

	token, err := auth.GenerateToken(user.ID.String(), user.Email, username, s.cfg.JWTSecret, s.cfg.JWTExpiryHours)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &models.AuthResponse{
		Token: token,
		User: models.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			Profile:   profileResp,
			CreatedAt: user.CreatedAt,
		},
	}, nil
}

func (s *authService) GetMe(userID uuid.UUID) (*models.UserResponse, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	profile, err := s.profileRepo.FindByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get profile: %w", err)
	}

	var profileResp *models.ProfileResponse
	if profile != nil {
		socials, _ := s.profileRepo.GetSocialLinks(userID)
		dtoSocials := make([]models.SocialLinkDTO, 0, len(socials))
		for _, sl := range socials {
			dtoSocials = append(dtoSocials, models.SocialLinkDTO{
				Platform: sl.Platform,
				URL:      sl.URL,
			})
		}

		profileResp = &models.ProfileResponse{
			ID:          profile.ID,
			UserID:      profile.UserID,
			Username:    profile.Username,
			FullName:    profile.FullName,
			Bio:         profile.Bio,
			AvatarURL:   profile.AvatarURL,
			Location:    profile.Location,
			Website:     profile.Website,
			SocialLinks: dtoSocials,
			CreatedAt:   profile.CreatedAt,
			UpdatedAt:   profile.UpdatedAt,
		}
	}

	return &models.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Profile:   profileResp,
		CreatedAt: user.CreatedAt,
	}, nil
}
