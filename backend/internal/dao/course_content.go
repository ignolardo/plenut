package dao

import (
	"fmt"

	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type CourseContentDaoDB struct {
	engine *gorm.DB
}

type CourseContentDao interface {
	CreateCourseContent(course_id uint32, permissions []Permission, pages []Page, participants []Participant) (*CourseContentModel, error)
	GetCourseContent(id uint32) (*CourseContentModel, error)
	GetCourseContentByCourseID(course_id uint32) (*CourseContentModel, error)
}

func NewCourseContentDaoDB(db *gorm.DB) *CourseContentDaoDB {
	return &CourseContentDaoDB{engine: db}
}

func (c *CourseContentDaoDB) CreateCourseContent(
	course_id uint32,
	permissions []Permission,
	pages []Page,
	participants []Participant,
) (*CourseContentModel, error) {

	log.Info("course id : " + fmt.Sprint(course_id))
	course_content := CourseContentModel{
		CourseID:     course_id,
		Permissions:  permissions,
		Pages:        pages,
		Participants: participants,
		Model: &Model{
			IsDel: 0,
		},
	}

	if err := c.engine.Create(course_content).Error; err != nil {
		return nil, err
	}

	return &course_content, nil

}

func (c *CourseContentDaoDB) GetCourseContent(id uint32) (*CourseContentModel, error) {
	var course_content CourseContentModel
	db := c.engine.Where("id = ? AND is_del = ?", id, 0)
	if err := db.First(&course_content).Error; err != nil {
		return nil, err
	}
	return &course_content, nil
}

func (c *CourseContentDaoDB) GetCourseContentByCourseID(course_id uint32) (*CourseContentModel, error) {
	var course_content CourseContentModel
	db := c.engine.Where("course_id = ? AND is_del = ?", course_id, 0)
	if err := db.First(&course_content).Error; err != nil {
		return nil, err
	}
	return &course_content, nil
}
