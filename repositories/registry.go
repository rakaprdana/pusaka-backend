package repositories

import (
	"context"
	skripsi "pusaka-backend/repositories/skripsi"
	user "pusaka-backend/repositories/user"

	"gorm.io/gorm"
)

type Registry struct {
	db *gorm.DB
}

type IRepositoryRegistry interface {
	Transaction(ctx context.Context, fn func(txRepo IRepositoryRegistry) error) error
	GetUser() user.IUserRepository
	GetSkripsi() skripsi.ISkripsiRepostiory
}

func NewRepositoryRegistry(db *gorm.DB) IRepositoryRegistry {
	return &Registry{db: db}
}
func (r *Registry) Transaction(
	ctx context.Context,
	fn func(txRepo IRepositoryRegistry) error,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(NewRepositoryRegistry(tx))
	})
}

func (r *Registry) GetUser() user.IUserRepository {
	return user.NewUserRepository(r.db)
}

func (r *Registry) GetSkripsi() skripsi.ISkripsiRepostiory {
	return skripsi.NewSkripsiRepository(r.db)
}
