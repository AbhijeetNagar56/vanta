package repositories

import (
	"errors"
	"strings"

	"jet/internals/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ProfileRepository interface {
	Create(profile *models.Profile) error
	FindByUserID(userID uuid.UUID) (*models.Profile, error)
	FindByUsername(username string) (*models.Profile, error)
	ExistsByUsername(username string) (bool, error)
	Update(profile *models.Profile) error
	Search(query string, limit, offset int) ([]models.Profile, int64, error)
	GetSocialLinks(userID uuid.UUID) ([]models.SocialLink, error)
	UpsertSocialLinks(userID uuid.UUID, links []models.SocialLink) error
}

type profileRepository struct {
	db *gorm.DB
}

func NewProfileRepository(db *gorm.DB) ProfileRepository {
	return &profileRepository{db: db}
}

func (r *profileRepository) Create(profile *models.Profile) error {
	profile.Username = strings.ToLower(strings.TrimSpace(profile.Username))
	return r.db.Create(profile).Error
}

func (r *profileRepository) FindByUserID(userID uuid.UUID) (*models.Profile, error) {
	var profile models.Profile
	if err := r.db.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

func (r *profileRepository) FindByUsername(username string) (*models.Profile, error) {
	var profile models.Profile
	clean := strings.ToLower(strings.TrimSpace(username))
	if err := r.db.Where("LOWER(username) = ?", clean).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

func (r *profileRepository) ExistsByUsername(username string) (bool, error) {
	var count int64
	clean := strings.ToLower(strings.TrimSpace(username))
	if err := r.db.Model(&models.Profile{}).Where("LOWER(username) = ?", clean).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *profileRepository) Update(profile *models.Profile) error {
	return r.db.Save(profile).Error
}

func (r *profileRepository) Search(query string, limit, offset int) ([]models.Profile, int64, error) {
	var profiles []models.Profile
	var total int64

	q := strings.TrimSpace(query)
	dbQuery := r.db.Model(&models.Profile{})

	if q != "" {
		likePattern := "%" + strings.ToLower(q) + "%"
		dbQuery = dbQuery.Where("LOWER(username) LIKE ? OR LOWER(full_name) LIKE ? OR LOWER(bio) LIKE ?",
			likePattern, likePattern, likePattern)
	}

	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 20
	}

	if err := dbQuery.Order("created_at DESC").Limit(limit).Offset(offset).Find(&profiles).Error; err != nil {
		return nil, 0, err
	}

	return profiles, total, nil
}

func (r *profileRepository) GetSocialLinks(userID uuid.UUID) ([]models.SocialLink, error) {
	var links []models.SocialLink
	if err := r.db.Where("user_id = ?", userID).Find(&links).Error; err != nil {
		return nil, err
	}
	return links, nil
}

func (r *profileRepository) UpsertSocialLinks(userID uuid.UUID, links []models.SocialLink) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Delete existing links for clean replacement or upsert
		if err := tx.Where("user_id = ?", userID).Delete(&models.SocialLink{}).Error; err != nil {
			return err
		}

		if len(links) == 0 {
			return nil
		}

		for i := range links {
			links[i].UserID = userID
		}

		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "platform"}},
			DoUpdates: clause.AssignmentColumns([]string{"url", "updated_at"}),
		}).Create(&links).Error
	})
}
