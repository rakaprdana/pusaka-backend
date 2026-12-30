package routes

import (
	controllers "pusaka-backend/controllers"
	skripsi "pusaka-backend/routes/skripsi"
	user "pusaka-backend/routes/user"

	"github.com/gin-gonic/gin"
)

type Registry struct {
	group      *gin.RouterGroup
	controller controllers.IControllerRegistry
}

type IRouteRegistry interface {
	Serve()
}

func NewRouteRegistry(controller controllers.IControllerRegistry, group *gin.RouterGroup) IRouteRegistry {
	return &Registry{controller: controller, group: group}
}

func (r *Registry) userRoute() user.IUserRoute {
	return user.NewUserRoute(r.controller, r.group)
}

func (r *Registry) skripsiRoute() skripsi.ISkripsiRoute {
	return skripsi.NewSkripsiRoute(r.controller, r.group)
}

func (r *Registry) Serve() {
	r.userRoute().Run()
	r.skripsiRoute().Run()
}
