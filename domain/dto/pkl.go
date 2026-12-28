package dto

import (
	"pusaka-backend/constants"
	"time"

	"github.com/google/uuid"
)

type PKLRequest struct {
	NIM      string             `form:"nim" validate:"required"`
	Category constants.Category `form:"category" validate:"required"`
	Author   string             `form:"author" validate:"required"`
	Title    string             `form:"title" validate:"required"`
	Location LocationRequest    `form:"location" validate:"required"`
}

type PKLResponse struct {
	UUID      uuid.UUID          `json:"uuid"`
	NIM       string             `json:"nim"`
	Category  constants.Category `json:"category"`
	Author    string             `json:"author"`
	Title     string             `json:"title"`
	Location  LocationRequest    `json:"location"`
	CreatedAt *time.Time         `json:"created_at"`
	UpdatedAt *time.Time         `json:"updated_at"`
	DeletedAt *time.Time         `json:"deleted_at"`
	IsDeleted bool               `json:"is_deleted"`
}

type PKLDetailResponse struct {
	UUID      uuid.UUID          `json:"uuid"`
	NIM       string             `json:"nim"`
	Category  constants.Category `json:"category"`
	Author    string             `json:"author"`
	Title     string             `json:"title"`
	Location  LocationRequest    `json:"location"`
	CreatedAt *time.Time         `json:"created_at"`
	UpdatedAt *time.Time         `json:"updated_at"`
	DeletedAt *time.Time         `json:"deleted_at"`
	IsDeleted bool               `json:"is_deleted"`
}

type PKLRequestParam struct {
	Page       int     `form:"page" validate:"required"`
	Limit      int     `form:"limit" validate:"required"`
	SortColumn *string `form:"sortColumn"`
	SortOrder  *string `form:"sortOrder"`
}
