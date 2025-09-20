package entity

import "plenut-backend/internal/dao"

type CourseEntity struct {
	ID           uint32 `json:"id"`
	Title        string `json:"title"`
	Desc         string `json:"description"`
	ThumbnailURL string `json:"thumbnail_url"`
	State        uint8  `json:"state"`
	ModifiedBy   string `json:"modified_by"`
	IsDel        uint8  `json:"is_del"`
}

type CourseContentEntity struct {
	ID           uint32            `json:"id"`
	CourseID     uint32            `json:"course_id"`
	Permissions  []dao.Permission  `json:"permissions"`
	Pages        []dao.Page        `json:"pages"`
	Participants []dao.Participant `json:"participants"`
	ModifiedBy   string            `json:"modified_by"`
	IsDel        uint8             `json:"is_del"`
}
