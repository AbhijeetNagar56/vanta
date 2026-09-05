package services

import (
	"fmt"

	"jet/internals/models"
	"jet/internals/repositories"

	"github.com/google/uuid"
)

type UserService interface {
	SearchUsers(query string, limit, offset int) ([]models.ProfileResponse, int64, error)
	GetUserByID(id uuid.UUID) (*models.UserResponse, error)
}

type userService struct {
	userRepo    repositories.UserRepository
	profileRepo repositories.ProfileRepository
}

func NewUserService(userRepo repositories.UserRepository, profileRepo repositories.ProfileRepository) UserService {
	return &userService{
		userRepo:    userRepo,
		profileRepo: profileRepo,
	}
}

func (s *userService) SearchUsers(query string, limit, offset int) ([]models.ProfileResponse, int64, error) {
	profiles, total, err := s.profileRepo.Search(query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to search profiles: %w", err)
	}

	results := make([]models.ProfileResponse, 0, len(profiles))
	for _, p := range profiles {
		socials, _ := s.profileRepo.GetSocialLinks(p.UserID)
		dtoSocials := make([]models.SocialLinkDTO, 0, len(socials))
		for _, sl := range socials {
			dtoSocials = append(dtoSocials, models.SocialLinkDTO{
				Platform: sl.Platform,
				URL:      sl.URL,
			})
		}

		results = append(results, models.ProfileResponse{
			ID:          p.ID,
			UserID:      p.UserID,
			Username:    p.Username,
			FullName:    p.FullName,
			Bio:         p.Bio,
			AvatarURL:   p.AvatarURL,
			Location:    p.Location,
			Website:     p.Website,
			SocialLinks: dtoSocials,
			CreatedAt:   p.CreatedAt,
			UpdatedAt:   p.UpdatedAt,
		})
	}

	return results, total, nil
}

func (s *userService) GetUserByID(id uuid.UUID) (*models.UserResponse, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	profile, _ := s.profileRepo.FindByUserID(id)
	var profileResp *models.ProfileResponse
	if profile != nil {
		profileResp = &models.ProfileResponse{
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
	}

	return &models.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Profile:   profileResp,
		CreatedAt: user.CreatedAt,
	}, nil
}
