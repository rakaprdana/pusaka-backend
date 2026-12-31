package services

import (
	"context"
	commErr "pusaka-backend/common/errors"
	"pusaka-backend/common/utils"
	"pusaka-backend/constants"
	constErr "pusaka-backend/constants/errors"
	"pusaka-backend/domain/dto"
	"pusaka-backend/domain/models"
	"pusaka-backend/repositories"
)

type SkripsiService struct {
	repository repositories.IRepositoryRegistry
}

type ISkripsiService interface {
	GetAllSkripsi(context.Context, *dto.SkripsiRequestParam) (*utils.PaginatioResult, error)
	GetByUUID(context.Context, string) (*dto.SkripsiResponse, error)
	Create(context.Context, *dto.SkripsiRequest) (*dto.SkripsiResponse, error)
	Update(context.Context, string, *dto.SkripsiRequest) (*dto.SkripsiResponse, error)
	Delete(context.Context, string) error
}

func NewSkripsiService(repository repositories.IRepositoryRegistry) ISkripsiService {
	return &SkripsiService{
		repository: repository,
	}
}

func (s *SkripsiService) isNIMExists(ctx context.Context, nimUser string) bool {
	nim, err := s.repository.GetSkripsi().FindByNim(ctx, nimUser)
	if err != nil {
		return false
	}

	if nim != nil {
		return true
	}
	return false
}

func (s *SkripsiService) isTitleSkripsiExists(ctx context.Context, titleSkripsi string) bool {
	title, err := s.repository.GetSkripsi().FindByTitle(ctx, titleSkripsi)
	if err != nil {
		return false
	}

	if title != nil {
		return true
	}

	return false
}

func (s *SkripsiService) GetAllSkripsi(ctx context.Context, param *dto.SkripsiRequestParam) (
	*utils.PaginatioResult,
	error,
) {
	skripsis, total, err := s.repository.GetSkripsi().FindAllSkripsi(ctx, param)
	if err != nil {
		return nil, err
	}

	skripsiResult := make([]dto.SkripsiResponse, 0, len(skripsis))
	for _, skripsi := range skripsis {
		skripsiResult = append(skripsiResult, dto.SkripsiResponse{
			UUID:      skripsi.UUID,
			NIM:       skripsi.NIM,
			Author:    skripsi.Author,
			Title:     skripsi.Title,
			Category:  constants.Category(skripsi.Category),
			Location:  dto.LocationRequest(skripsi.Location),
			CreatedAt: skripsi.CreatedAt,
			UpdatedAt: skripsi.UpdatedAt,
			DeletedAt: skripsi.DeletedAt,
			IsDeleted: skripsi.IsDeleted,
		})
	}

	pagination := &utils.PaginationParam{
		Count: int(total),
		Page:  param.Page,
		Limit: param.Limit,
		Data:  skripsiResult,
	}

	res := utils.GeneratePagination(*pagination)
	return &res, nil
}
func (s *SkripsiService) GetByUUID(ctx context.Context, uuid string) (
	*dto.SkripsiResponse,
	error,
) {
	skripsi, err := s.repository.GetSkripsi().FindByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}

	skripsiResult := dto.SkripsiResponse{
		UUID:      skripsi.UUID,
		NIM:       skripsi.NIM,
		Author:    skripsi.Author,
		Title:     skripsi.Title,
		Category:  constants.Category(skripsi.Category),
		Abstract:  skripsi.Abstract,
		Location:  dto.LocationRequest(skripsi.Location),
		CreatedAt: skripsi.CreatedAt,
		UpdatedAt: skripsi.UpdatedAt,
		DeletedAt: skripsi.DeletedAt,
		IsDeleted: skripsi.IsDeleted,
	}

	return &skripsiResult, nil
}
func (s *SkripsiService) Create(ctx context.Context, req *dto.SkripsiRequest) (
	*dto.SkripsiResponse,
	error,
) {
	var skripsi *models.Skripsi

	err := s.repository.Transaction(ctx, func(txRepo repositories.IRepositoryRegistry) error {
		var err error
		skripsi, err = txRepo.GetSkripsi().Create(ctx, &models.Skripsi{
			NIM:      req.NIM,
			Author:   req.Author,
			Title:    req.Title,
			Category: string(req.Category),
			Abstract: req.Abstract,
			Location: models.Location(req.Location),
		})

		if err != nil {
			return err
		}

		if s.isNIMExists(ctx, req.NIM) {
			return constErr.ErrNIMExists
		}

		if s.isTitleSkripsiExists(ctx, req.Title) {
			return constErr.ErrSkripsiExists
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	res := &dto.SkripsiResponse{
		UUID:      skripsi.UUID,
		NIM:       skripsi.NIM,
		Author:    skripsi.Author,
		Title:     skripsi.Title,
		Category:  constants.Category(skripsi.Category),
		Abstract:  skripsi.Abstract,
		Location:  dto.LocationRequest(skripsi.Location),
		CreatedAt: skripsi.CreatedAt,
		UpdatedAt: skripsi.UpdatedAt,
		DeletedAt: skripsi.DeletedAt,
		IsDeleted: skripsi.IsDeleted,
	}

	return res, nil
}
func (s *SkripsiService) Update(ctx context.Context, uuid string, req *dto.SkripsiRequest) (
	*dto.SkripsiResponse,
	error,
) {
	var skripsi *models.Skripsi

	err := s.repository.Transaction(ctx, func(txRepo repositories.IRepositoryRegistry) error {
		var err error

		skripsi, err = txRepo.GetSkripsi().FindByUUID(ctx, uuid)
		if err != nil {
			return commErr.WrapError(constErr.ErrSkripsiNotFound)
		}

		skripsi, err = txRepo.GetSkripsi().Update(ctx, uuid, &models.Skripsi{
			NIM:      skripsi.NIM,
			Author:   skripsi.Author,
			Title:    skripsi.Title,
			Category: skripsi.Category,
			Abstract: skripsi.Abstract,
			Location: skripsi.Location,
		})

		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	res := &dto.SkripsiResponse{
		UUID:      skripsi.UUID,
		NIM:       skripsi.NIM,
		Author:    skripsi.Author,
		Title:     skripsi.Title,
		Category:  constants.Category(skripsi.Category),
		Abstract:  skripsi.Abstract,
		Location:  dto.LocationRequest(skripsi.Location),
		CreatedAt: skripsi.CreatedAt,
		UpdatedAt: skripsi.UpdatedAt,
		DeletedAt: skripsi.DeletedAt,
	}

	return res, nil
}
func (s *SkripsiService) Delete(ctx context.Context, uuid string) error {
	_, err := s.repository.GetSkripsi().FindByUUID(ctx, uuid)
	if err != nil {
		return commErr.WrapError(constErr.ErrSkripsiNotFound)
	}

	err = s.repository.GetSkripsi().Delete(ctx, uuid)
	if err != nil {
		return err
	}

	return nil
}
