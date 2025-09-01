package server

import (
	"context"
	"net/http"

	"plenut-backend/internal/middleware"
	"plenut-backend/pkg/configs"
	"plenut-backend/server/router"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Server struct {
	Router *gin.Engine
	Srv    *http.Server
	//Log    zerolog.Logger
	Config *configs.Config
	DB     *gorm.DB
}

func NewServer(cfg *configs.Config, db *gorm.DB) *Server {
	r := gin.New()

	middleware.UseDefault(r, cfg)

	router.SetRouters(r, cfg, db)

	srv := &http.Server{
		Addr:           ":" + cfg.Server.HTTPPort,
		Handler:        r,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.ReadTimeout,
		MaxHeaderBytes: 1 << 20,
	}

	return &Server{
		Config: cfg,
		Srv:    srv,
		Router: r,
		DB:     db,
	}
}

func (s *Server) Serve() error {
	go func() {
		log.Info("Starting server at port " + s.Config.Server.HTTPPort)
		if err := s.Srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal("HTTP Server Error.", err)
		}
	}()

	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.Srv.Shutdown(ctx)
}
