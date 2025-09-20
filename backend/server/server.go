// SPDX-License-Identifier: GPL-3.0-or-later
//
// Copyright (C) 2025 Ignacio Rivadero
//
// Plenut is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// Plenut is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

/*
 *	plenut backend server controller
 *
 *	@author: Ignacio Rivadero
 *
 */

package server

import (
	"context"
	"net/http"

	"plenut-backend/internal/middleware"
	"plenut-backend/pkg/configs"
	"plenut-backend/server/api"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

/* Backend server structure */
type Server struct {
	// Gin Engine as router
	Router *gin.Engine
	// HTTP Server structure
	Srv *http.Server
	// Configuration structure
	Config *configs.Config
	// Database instance
	DB *gorm.DB
}

/* Create new backend server instance */
func NewServer(cfg *configs.Config, db *gorm.DB) *Server {
	/* Create gin engine */
	r := gin.New()

	/* Set default middlewares */
	middleware.UseDefault(r, cfg)

	/* Set all routers */
	api.SetRouters(r, cfg, db)

	/* Create http server */
	srv := &http.Server{
		// HTTP Address
		Addr: ":" + cfg.Server.HTTPPort,
		// Set gin engine as server handler
		Handler: r,
		// Set read and write timeouts from config
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.ReadTimeout,
		MaxHeaderBytes: 1 << 20,
	}

	// Backend server instance
	return &Server{
		Config: cfg,
		Srv:    srv,
		Router: r,
		DB:     db,
	}
}

/* Backend server init up function */
func (s *Server) Serve() error {
	go func() {
		log.Info("Starting server at port " + s.Config.Server.HTTPPort)
		if err := s.Srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal("HTTP Server Error.", err)
		}
	}()

	return nil
}

/* Shutdown backend server function */
func (s *Server) Shutdown(ctx context.Context) error {
	return s.Srv.Shutdown(ctx)
}
