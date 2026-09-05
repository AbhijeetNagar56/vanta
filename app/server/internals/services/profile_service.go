package services

import (
	"errors"
	"fmt"

	"jet/internals/models"
	"jet/internals/repositories"

	"github.com/google/uuid"
)

type ProfileService interface {
	GetProfile(username string) (*models.ProfileResponse, error)
	GetMyProfile(userID uuid.UUID) (*models.ProfileResponse, error)
	UpdateProfile(userID uuid.UUID, req models.UpdateProfileRequest) (*models.ProfileResponse, error)
	UpdateSocialLinks(userID uuid.UUID, links []models.SocialLinkDTO) ([]models.SocialLinkDTO, error)
}

type profileService struct {
	profileRepo repositories.ProfileRepository
}

func NewProfileService(profileRepo repositories.ProfileRepository) ProfileService {
	return &profileService{profileRepo: profileRepo}
}

func (s *profileService) GetProfile(username string) (*models.ProfileResponse, error) {
	profile, err := s.profileRepo.FindByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("failed to query profile: %w", err)
	}
	if profile == nil {
		return nil, errors.New("profile not found")
	}

	socials, err := s.profileRepo.GetSocialLinks(profile.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get social links: %w", err)
	}

	dtoSocials := make([]models.SocialLinkDTO, 0, len(socials))
	for _, sl := range socials {
		dtoSocials = append(dtoSocials, models.SocialLinkDTO{
			Platform: sl.Platform,
			URL:      sl.URL,
		})
	}

	return &models.ProfileResponse{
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
	}, nil
}

func (s *profileService) GetMyProfile(userID uuid.UUID) (*models.ProfileResponse, error) {
	profile, err := s.profileRepo.FindByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query profile: %w", err)
	}
	if profile == nil {
		return nil, errors.New("profile not found")
	}

	socials, err := s.profileRepo.GetSocialLinks(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get social links: %w", err)
	}

	dtoSocials := make([]models.SocialLinkDTO, 0, len(socials))
	for _, sl := range socials {
		dtoSocials = append(dtoSocials, models.SocialLinkDTO{
			Platform: sl.Platform,
			URL:      sl.URL,
		})
	}

	return &models.ProfileResponse{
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
	}, nil
}

func (s *profileService) UpdateProfile(userID uuid.UUID, req models.UpdateProfileRequest) (*models.ProfileResponse, error) {
	profile, err := s.profileRepo.FindByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get profile: %w", err)
	}
	if profile == nil {
		return nil, errors.New("profile not found")
	}

	if req.FullName != nil {
		profile.FullName = *req.FullName
	}
	if req.Bio != nil {
		profile.Bio = *req.Bio
	}
	if req.AvatarURL != nil {
		profile.AvatarURL = *req.AvatarURL
	}
	if req.Location != nil {
		profile.Location = *req.Location
	}
	if req.Website != nil {
		profile.Website = *req.Website
	}

	if err := s.profileRepo.Update(profile); err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}

	return s.GetMyProfile(userID)
}

func (s *profileService) UpdateSocialLinks(userID uuid.UUID, links []models.SocialLinkDTO) ([]models.SocialLinkDTO, error) {
	socialModels := make([]models.SocialLink, 0, len(links))
	for _, l := range links {
		socialModels = append(socialModels, models.SocialLink{
			UserID:   userID,
			Platform: l.Platform,
			URL:      l.URL,
		})
	}

	if err := s.profileRepo.UpsertSocialLinks(userID, socialModels); err != nil {
		return nil, fmt.Errorf("failed to update social links: %w", err)
	}

	saved, err := s.profileRepo.GetSocialLinks(userID)
	if err != nil {
		return nil, err
	}

	dtos := make([]models.SocialLinkDTO, 0, len(saved))
	for _, sl := range saved {
		dtos = append(dtos, models.SocialLinkDTO{
			Platform: sl.Platform,
			URL:      sl.URL,
		})
	}
	return dtos, nil
}
