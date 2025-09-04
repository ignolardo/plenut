package server

import (
	"plenut-backend/internal/service"
	"plenut-backend/pkg/app"
	"plenut-backend/pkg/configs"
	"plenut-backend/pkg/convert"
	"plenut-backend/pkg/errcode"
	"plenut-backend/pkg/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CoursesRouter struct {
	db  *gorm.DB
	cfg *configs.Config
}

func NewCoursesRouter(db *gorm.DB, cfg *configs.Config) CoursesRouter {
	return CoursesRouter{
		db,
		cfg,
	}
}

func (cr *CoursesRouter) Create(c *gin.Context) {
	req := service.CreateCourseRequest{}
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

func (cr *CoursesRouter) Get(c *gin.Context) {
	req := service.GetCourseRequest{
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

func (cr *CoursesRouter) Delete(c *gin.Context) {
	req := service.DeleteCourseRequest{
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
