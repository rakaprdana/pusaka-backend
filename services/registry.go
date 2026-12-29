package services

import (
	"pusaka-backend/repositories"
	skripsi "pusaka-backend/services/skripsi"
	user "pusaka-backend/services/users"
)

type Registry struct {
	repository repositories.IRepositoryRegistry
}

type IServiceRegistry interface {
	GetUser() user.IUserService
	GetSkripsi() skripsi.ISkripsiService
}

func NewServiceRegistry(repository repositories.IRepositoryRegistry) IServiceRegistry {
	return &Registry{repository: repository}
}

func (r *Registry) GetUser() user.IUserService {
	return user.NewUserService(r.repository)
}

func (r *Registry) GetSkripsi() skripsi.ISkripsiService {
	return skripsi.NewSkripsiService(r.repository)
}
