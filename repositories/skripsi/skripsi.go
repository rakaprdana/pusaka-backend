package repositories

import (
	"context"
	"errors"
	"fmt"
	commErr "pusaka-backend/common/errors"
	constErr "pusaka-backend/constants/errors"
	"pusaka-backend/domain/dto"
	"pusaka-backend/domain/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SkripsiRepository struct {
	db *gorm.DB
}

type ISkripsiRepostiory interface {
	FindAllSkripsi(context.Context, *dto.SkripsiRequestParam) ([]models.Skripsi, int64, error)
	FindByUUID(context.Context, string) (*models.Skripsi, error)
	Create(context.Context, *models.Skripsi) (*models.Skripsi, error)
	Update(context.Context, string, *models.Skripsi) (*models.Skripsi, error)
	Delete(context.Context, string) error
	FindByNim(context.Context, string) (*models.Skripsi, error)
	FindByTitle(context.Context, string) (*models.Skripsi, error)
}

func NewSkripsiRepository(db *gorm.DB) ISkripsiRepostiory {
	return &SkripsiRepository{
		db: db,
	}
}

func (s *SkripsiRepository) FindAllSkripsi(ctx context.Context, param *dto.SkripsiRequestParam) (
	[]models.Skripsi,
	int64,
	error,
) {
	var (
		skripsis []models.Skripsi
		sort     string
		total    int64
	)

	order := "desc"

	if param.SortOrder != nil && *param.SortOrder != "" {
		order = *param.SortOrder
	}

	if param.SortColumn != nil && *param.SortColumn != "" {
		sort = fmt.Sprintf("%s %s", *param.SortColumn, order)
	} else {
		sort = "created_at desc"
	}

	limit := param.Limit
	offset := (param.Page - 1) * limit

	err := s.db.
		WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order(sort).
		Find(&skripsis).Error
	if err != nil {
		return nil, 0, commErr.WrapError(constErr.ErrSQLError)
	}

	err = s.db.
		WithContext(ctx).
		Model(&models.Skripsi{}).
		Count(&total).Error

	if err != nil {
		return nil, 0, commErr.WrapError(constErr.ErrSQLError)
	}

	return skripsis, total, nil
}

func (s *SkripsiRepository) FindByUUID(ctx context.Context, uuid string) (
	*models.Skripsi,
	error,
) {
	var skripsi models.Skripsi

	if err := s.db.WithContext(ctx).Where("uuid =?", uuid).First(&skripsi).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commErr.WrapError(constErr.ErrSkripsiNotFound)
		}

		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &skripsi, nil
}
func (s *SkripsiRepository) Create(ctx context.Context, req *models.Skripsi) (
	*models.Skripsi,
	error,
) {
	skripsi := models.Skripsi{
		UUID:     uuid.New(),
		NIM:      req.NIM,
		Author:   req.Author,
		Title:    req.Title,
		Abstract: req.Abstract,
		Category: string(req.Category),
		Location: models.Location(req.Location),
	}

	if err := s.db.WithContext(ctx).Create(&skripsi).Error; err != nil {
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &skripsi, nil
}
func (s *SkripsiRepository) Update(ctx context.Context, uuid string, req *models.Skripsi) (
	*models.Skripsi,
	error,
) {
	skripsi := models.Skripsi{
		NIM:      req.NIM,
		Author:   req.Author,
		Title:    req.Title,
		Category: string(req.Category),
		Abstract: req.Abstract,
		Location: models.Location(req.Location),
	}

	if err := s.db.WithContext(ctx).Where("uuid =?", uuid).Updates(&skripsi).Error; err != nil {
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &skripsi, nil
}
func (s *SkripsiRepository) Delete(ctx context.Context, uuid string) error {
	req := models.Skripsi{}
	now := time.Now()

	if err := s.db.WithContext(ctx).Model(req).Where("uuid=?", uuid).Updates(map[string]interface{}{
		"is_deleted": true,
		"deleted_at": now,
	}).Error; err != nil {
		return commErr.WrapError(constErr.ErrSQLError)
	}

	return nil
}

func (s *SkripsiRepository) FindByNim(ctx context.Context, nimUser string) (
	*models.Skripsi,
	error,
) {
	var nim models.Skripsi
	if err := s.db.WithContext(ctx).Where("nim =?", nimUser).First(&nim).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, constErr.ErrNIMExists
		}
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}
	return &nim, nil
}
func (s *SkripsiRepository) FindByTitle(ctx context.Context, titleSkripsi string) (
	*models.Skripsi,
	error,
) {
	var title models.Skripsi
	if err := s.db.WithContext(ctx).Where("title =?", titleSkripsi).First(&title).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, constErr.ErrSkripsiNotFound
		}
		return nil, commErr.WrapError(constErr.ErrSQLError)
	}

	return &title, nil
}
