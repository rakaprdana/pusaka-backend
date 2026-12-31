package routes

import (
	"pusaka-backend/controllers"
	"pusaka-backend/middlewares"

	"github.com/gin-gonic/gin"
)

type SkripsiRoute struct {
	controller controllers.IControllerRegistry
	group      *gin.RouterGroup
}

type ISkripsiRoute interface {
	Run()
}

func NewSkripsiRoute(
	controller controllers.IControllerRegistry,
	group *gin.RouterGroup,
) ISkripsiRoute {
	return &SkripsiRoute{
		controller: controller,
		group:      group,
	}
}

func (s *SkripsiRoute) Run() {
	group := s.group.Group("/skripsi")

	group.GET("/pagination", s.controller.GetSkripsiController().GetAllSkripsi)
	group.GET("/:uuid", s.controller.GetSkripsiController().GetByUUID)
	group.POST("/", middlewares.Authenticated(), s.controller.GetSkripsiController().Create)
	group.PUT("/:uuid", middlewares.Authenticated(), s.controller.GetSkripsiController().Update)
	group.DELETE("/:uuid", middlewares.Authenticated(), s.controller.GetSkripsiController().Delete)
}
