package controllers

import (
	skripsi "pusaka-backend/controllers/skripsi"
	user "pusaka-backend/controllers/user"
	"pusaka-backend/services"
)

type Registry struct {
	service services.IServiceRegistry
}

type IControllerRegistry interface {
	GetUserController() user.IUserController
	GetSkripsiController() skripsi.ISkripsiController
}

func NewControlerRegistry(service services.IServiceRegistry) IControllerRegistry {
	return &Registry{service: service}
}

func (r *Registry) GetUserController() user.IUserController {
	return user.NewUserController(r.service)
}

func (r *Registry) GetSkripsiController() skripsi.ISkripsiController {
	return skripsi.NewSkripsiController(r.service)
}
