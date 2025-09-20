package service

import (
	"context"
	"plenut-backend/internal/domain"
	"plenut-backend/internal/entity"
	"plenut-backend/internal/request"

	"gorm.io/gorm"
)

/* type GetCourseRequest struct {
	ID    uint32 `form:"id" binding:"required,gte=1"`
	State uint8  `form:"state,default=1" binding:"oneof=0 1"`
}

type CourseContentRequest struct {
	Permissions  []dao.Permission  `form:"permissions" binding:"required"`
	Pages        []dao.Page        `form:"pages" binding:"required"`
	Participants []dao.Participant `form:"participants" binding:"required"`
}

type CreateCourseRequest struct {
	Title        string               `form:"title" binding:"required,min=2,max=100"`
	Desc         string               `form:"description" binding:"required,min=2,max=255"`
	ThumbnailURL string               `form:"thumbnail_url" binding:"required,url"`
	State        uint8                `form:"state,default=1" binding:"oneof=0 1"`
	Content      CourseContentRequest `form:"content,default={permissions:[],pages:[],participants:[]}"`
}

type DeleteCourseRequest struct {
	ID uint32 `form:"id" binding:"required,gte=1"`
} */

type CourseService struct {
	ctx    context.Context
	db     *gorm.DB
	domain *domain.CourseDomain
}

func NewCourseService(ctx context.Context, db *gorm.DB) *CourseService {
	return &CourseService{
		ctx:    ctx,
		db:     db,
		domain: domain.NewCourseDomain(ctx, db),
	}
}

func (s *CourseService) CreateCourse(param *request.CreateCourseRequest) error {
	return s.domain.CreateCourse(param.Title, param.Desc, param.ThumbnailURL, param.State, param.Content)
}

func (s *CourseService) GetCourse(param *request.GetCourseRequest) (*entity.CourseEntity, error) {
	course, err := s.domain.GetCourse(param.ID, param.State)
	if err != nil {
		return nil, err
	}

	return course, nil
}

func (s *CourseService) GetCourseContent(param *request.GetCourseRequest) (*entity.CourseContentEntity, error) {
	return s.domain.GetCourseContentByCourseID(param.ID)
}

func (s *CourseService) DeleteCourse(param *request.DeleteCourseRequest) error {
	return s.domain.DeleteCourse(param.ID)
}
