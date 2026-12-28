package services

import (
	"pusaka-backend/repositories"
	services "pusaka-backend/services/users"
)

type Registry struct {
	repository repositories.IRepositoryRegistry
}

// GetUser implements [IServiceRegistry].
func (r *Registry) GetUser() services.IUserService {
	return services.NewUserService(r.repository)
}

type IServiceRegistry interface {
	GetUser() services.IUserService
}

func NewServiceRegistry(repository repositories.IRepositoryRegistry) IServiceRegistry {
	return &Registry{repository: repository}
}
