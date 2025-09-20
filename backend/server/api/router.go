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
 *	backend server routing manager
 *
 *	@author: Ignacio Rivadero
 *
 */

package api

import (
	"net/http"
	"plenut-backend/pkg/app"
	"plenut-backend/pkg/configs"
	"plenut-backend/server/api/admin"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Routes setter function
func SetRouters(r *gin.Engine, cfg *configs.Config, db *gorm.DB) {
	// Courses router
	cR := admin.NewCoursesRouter(db, cfg)

	api := r.Group("/api")
	courses := api.Group("/courses")

	{
		// main route
		r.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, &app.ResponseSuccess{
				Code: 0,
				Msg:  "Good",
				Data: gin.H{},
			})
		})
		// ping route
		r.GET("/ping", func(c *gin.Context) {
			c.String(http.StatusOK, "%s", "pong")
		})

		/*
			Courses routes
		*/
		courses.GET("/:id", cR.Get)
		courses.GET("/content/:id", cR.GetContent)
		courses.POST("/", cR.Create)
		courses.DELETE("/:id", cR.Delete)
	}
}
