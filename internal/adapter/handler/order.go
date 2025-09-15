package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) getOrder(c *gin.Context) {
	uid := c.Param("id")
	order, err := h.orderService.Get(uid)
	if err != nil {
		newErrorResposnse(c, http.StatusInternalServerError, err.Error())
	}

	c.JSON(http.StatusOK, order)
}
