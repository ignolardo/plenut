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

package admin

import (
	"plenut-backend/internal/request"
	"plenut-backend/internal/service"
	"plenut-backend/pkg/app"
	"plenut-backend/pkg/configs"
	"plenut-backend/pkg/convert"
	"plenut-backend/pkg/errcode"
	"plenut-backend/pkg/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

/* Courses router struct */
type CoursesRouter struct {
	// Database instance
	db *gorm.DB
	// Configuration struct
	cfg *configs.Config
}

/* Create new courses router */
func NewCoursesRouter(db *gorm.DB, cfg *configs.Config) CoursesRouter {
	return CoursesRouter{
		db,
		cfg,
	}
}

/* POST handler */
func (cr *CoursesRouter) Create(c *gin.Context) {
	req := request.CreateCourseRequest{}
	res := app.NewResponse(c)

	if err := app.Validation(c, &req, res); err != nil {
		return
	}

	s := service.NewCourseService(c.Request.Context(), cr.db)
	err := s.CreateCourse(&req)
	if err != nil {
		logger.WithTrace(c).Errorf("Service could not create new course: %v", err)
		res.SendError(errcode.ErrorCreateCourseFail)
		return
	}

	res.Send(gin.H{})
}

/* GET handler */
func (cr *CoursesRouter) Get(c *gin.Context) {
	req := request.GetCourseRequest{
		ID: convert.StrTo(c.Param("id")).MustUInt32(),
	}
	res := app.NewResponse(c)

	if app.Validation(c, &req, res) != nil {
		return
	}

	s := service.NewCourseService(c.Request.Context(), cr.db)
	course, err := s.GetCourse(&req)
	if err != nil && err != gorm.ErrRecordNotFound {
		logger.WithTrace(c).Errorf("Service could not get desired course: %v", err)
		res.SendError(errcode.ErrorGetCourseFail)
		return
	} else if err == gorm.ErrRecordNotFound {
		res.SendError(errcode.ErrorGetCourseFail)
		return
	}

	res.Send(course)
}

/* GET Content handler */
func (cr *CoursesRouter) GetContent(c *gin.Context) {
	req := request.GetCourseRequest{
		ID: convert.StrTo(c.Param("id")).MustUInt32(),
	}
	res := app.NewResponse(c)

	if app.Validation(c, &req, res) != nil {
		return
	}

	s := service.NewCourseService(c.Request.Context(), cr.db)
	content, err := s.GetCourseContent(&req)
	if err != nil && err != gorm.ErrRecordNotFound {
		logger.WithTrace(c).Errorf("Service could not get desired course: %v", err)
		res.SendError(errcode.ErrorGetCourseFail)
		return
	} else if err == gorm.ErrRecordNotFound {
		res.SendError(errcode.ErrorGetCourseFail)
		return
	}

	res.Send(content)
}

/* DELETE handler */
func (cr *CoursesRouter) Delete(c *gin.Context) {
	req := request.DeleteCourseRequest{
		ID: convert.StrTo(c.Param("id")).MustUInt32(),
	}
	res := app.NewResponse(c)

	if app.Validation(c, &req, res) != nil {
		return
	}

	s := service.NewCourseService(c.Request.Context(), cr.db)
	err := s.DeleteCourse(&req)
	if err != nil && err != gorm.ErrRecordNotFound {
		logger.WithTrace(c).Errorf("Service could not find desired course: %v", err)
		res.SendError(errcode.ErrorGetCourseFail)
		return
	} else if err == gorm.ErrRecordNotFound {
		res.SendError(errcode.ErrorGetCourseFail)
		return
	}

	res.Send(gin.H{})
}
