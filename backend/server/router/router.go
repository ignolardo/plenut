package router

import (
	"net/http"
	"plenut-backend/pkg/configs"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ResponseSuccess struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

func SetRouters(r *gin.Engine, cfg *configs.Config, db *gorm.DB) {
	{
		r.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, &ResponseSuccess{
				Code: 0,
				Msg:  "Good",
				Data: gin.H{},
			})
		})
	}
}
