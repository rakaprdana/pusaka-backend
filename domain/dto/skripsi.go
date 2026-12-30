package dto

import (
	"pusaka-backend/constants"
	"time"

	"github.com/google/uuid"
)

type SkripsiRequest struct {
	UUID     string             `form:"uuid"`
	NIM      string             `form:"nim" validate:"required"`
	Category constants.Category `form:"category" validate:"required"`
	Author   string             `form:"author" validate:"required"`
	Title    string             `form:"title" validate:"required"`
	Abstract string             `form:"abstract" validate:"required"`
	Location LocationRequest    `form:"location" validate:"required"`
}

type LocationRequest struct {
	CabinetNumber int `form:"cabinetNumber" validate:"required"`
	DrawerNumber  int `form:"DrawerNumber" validate:"required"`
}

type SkripsiResponse struct {
	UUID      uuid.UUID          `json:"uuid"`
	NIM       string             `json:"nim"`
	Category  constants.Category `json:"category"`
	Author    string             `json:"author"`
	Title     string             `json:"title"`
	Abstract  string             `json:"abstract"`
	Location  LocationRequest    `json:"location"`
	CreatedAt *time.Time         `json:"created_at"`
	UpdatedAt *time.Time         `json:"updated_at"`
	DeletedAt *time.Time         `json:"deleted_at"`
	IsDeleted bool               `json:"is_deleted"`
}

type LocationResponse struct {
	CabinetNumber int `json:"cabinet_number"`
	DrawerNumber  int `json:"drawer_number"`
}

type SkripsiDetailResponse struct {
	UUID      uuid.UUID          `json:"uuid"`
	NIM       string             `json:"nim"`
	Category  constants.Category `json:"category"`
	Author    string             `json:"author"`
	Title     string             `json:"title"`
	Abstract  string             `json:"abstract"`
	Location  LocationRequest    `json:"location"`
	CreatedAt *time.Time         `json:"created_at"`
	UpdatedAt *time.Time         `json:"updated_at"`
	DeletedAt *time.Time         `json:"deleted_at"`
	IsDeleted bool               `json:"is_deleted"`
}

type SkripsiRequestParam struct {
	Page       int     `form:"page" validate:"required"`
	Limit      int     `form:"limit" validate:"required"`
	SortColumn *string `form:"sortColumn"`
	SortOrder  *string `form:"sortOrder"`
}
