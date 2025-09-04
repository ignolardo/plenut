package api

import (
	"net/http"
	"plenut-backend/pkg/configs"
	"plenut-backend/server/api/server"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ResponseSuccess struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

func SetRouters(r *gin.Engine, cfg *configs.Config, db *gorm.DB) {
	cR := server.NewCoursesRouter(db, cfg)
	api := r.Group("/api")
	{
		r.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, &ResponseSuccess{
				Code: 0,
				Msg:  "Good",
				Data: gin.H{},
			})
		})
		r.GET("/ping", func(c *gin.Context) {
			c.String(http.StatusOK, "%s", "pong")
		})
		api.GET("/courses/:id", cR.Get)
		api.POST("/courses", cR.Create)
		api.DELETE("/courses/:id", cR.Delete)
	}
}
