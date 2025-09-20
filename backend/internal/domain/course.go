package domain

import (
	"context"
	"plenut-backend/internal/dao"
	"plenut-backend/internal/entity"
	"plenut-backend/internal/request"

	"gorm.io/gorm"
)

type CourseDomain struct {
	ctx              context.Context
	courseDao        dao.CourseDao
	courseContentDao dao.CourseContentDao
}

func NewCourseDomain(ctx context.Context, db *gorm.DB) *CourseDomain {
	c := &CourseDomain{
		ctx:              ctx,
		courseDao:        dao.NewCourseDaoDB(db),
		courseContentDao: dao.NewCourseContentDaoDB(db),
	}
	return c
}

func (d *CourseDomain) CreateCourse(title string, desc string, image string, state uint8, content request.CreateCourseContentRequest) error {
	course, err := d.courseDao.CreateCourse(title, desc, image, state)
	if err != nil {
		return err
	}
	_, err = d.courseContentDao.CreateCourseContent(course.ID, content.Permissions, content.Pages, content.Participants)
	if err != nil {
		return err
	}

	return nil
}

func (d *CourseDomain) GetCourse(id uint32, state uint8) (*entity.CourseEntity, error) {
	course, err := d.courseDao.GetCourse(id, state)
	if err != nil {
		return nil, err
	}

	cE := &entity.CourseEntity{
		ID:           course.ID,
		Title:        course.Title,
		Desc:         course.Desc,
		ThumbnailURL: course.ThumbnailURL,
		State:        course.State,
		ModifiedBy:   course.ModifiedBy,
		IsDel:        course.IsDel,
	}

	return cE, nil
}

func (d *CourseDomain) GetCourseContentByCourseID(id uint32) (*entity.CourseContentEntity, error) {
	content, err := d.courseContentDao.GetCourseContentByCourseID(id)
	if err != nil {
		return nil, err
	}

	ccE := &entity.CourseContentEntity{
		ID:           content.ID,
		CourseID:     content.CourseID,
		Permissions:  content.Permissions,
		Pages:        content.Pages,
		Participants: content.Participants,
		ModifiedBy:   content.ModifiedBy,
		IsDel:        content.IsDel,
	}

	return ccE, nil
}

func (d *CourseDomain) DeleteCourse(id uint32) error {
	return d.courseDao.DeleteCourse(id)
}
