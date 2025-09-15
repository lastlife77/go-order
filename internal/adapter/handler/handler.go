package handler

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/lastlife77/go-order/internal/service"
)

type Handler struct {
	orderService *service.OrderService
}

func NewHandler(orderService *service.OrderService) *Handler {
	return &Handler{orderService: orderService}
}

func (h *Handler) InitRoutes(cordConfig cors.Config) *gin.Engine {
	router := gin.New()

	router.Use(cors.New(cordConfig))

	order := router.Group("/order")
	{
		order.GET("/:id", h.getOrder)
	}

	return router
}
