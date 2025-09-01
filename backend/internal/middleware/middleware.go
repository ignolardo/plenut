package middleware

import (
	"plenut-backend/internal/middleware/ratelimit"
	"plenut-backend/pkg/configs"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	swaggerfiles "github.com/swaggo/files"
	gswag "github.com/swaggo/gin-swagger"
)

func UseDefault(r *gin.Engine, cfg *configs.Config) {
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	if cfg.Ratelimit.Enable {
		limiter := ratelimit.New(cfg.Ratelimit.ConfigFile, cfg.Ratelimit.CPULoadThresh, cfg.Ratelimit.CPULoadStrategy)
		if limiter == nil {
			log.Error("Couldn't init rate limit middleware.")
		} else {
			r.Use(limiter)
		}
	}

	r.GET("/swagger/*any", gswag.WrapHandler(swaggerfiles.Handler))
}
