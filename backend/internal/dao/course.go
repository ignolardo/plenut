package dao

import (
	"gorm.io/gorm"
)

type CourseDaoDB struct {
	engine *gorm.DB
}

type CourseDao interface {
	CreateCourse(title string, desc string, image string, state uint8) (*CourseModel, error)
	GetCourse(id uint32, state uint8) (CourseModel, error)
	DeleteCourse(id uint32) error
}

func NewCourseDaoDB(db *gorm.DB) *CourseDaoDB {
	return &CourseDaoDB{engine: db}
}

func (cd *CourseDaoDB) CreateCourse(title string, desc string, image string, state uint8) (*CourseModel, error) {
	course := CourseModel{
		Title:        title,
		Desc:         desc,
		ThumbnailURL: image,
		State:        state,
		Model: &Model{
			IsDel: 0,
		},
	}

	if err := cd.engine.Create(&course).Error; err != nil {
		return nil, err
	}

	return &course, nil
}

func (cd *CourseDaoDB) GetCourse(id uint32, state uint8) (CourseModel, error) {
	var course CourseModel

	db := cd.engine.Where("id = ? AND state = ? AND is_del = 0", id, state)
	//db := cd.engine.Where("id = ? AND state = ?", id, state)
	/* if err := db.First(&course).Error; err != nil && err != gorm.ErrRecordNotFound {
		log.Info("SOMETHING TOO WRONG")
		return course, err
	} */

	if err := db.First(&course).Error; err != nil {
		return course, err
	}

	return course, nil
}

func (cd *CourseDaoDB) DeleteCourse(id uint32) error {
	course := CourseModel{Model: &Model{ID: id}}
	return cd.engine.Where("id = ? AND is_del = ?", id, 0).Delete(&course).Error
}
