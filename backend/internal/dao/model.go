package dao

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

var (
	StateOpen  = 1
	StateClose = 0
)

type Model struct {
	ID         uint32 `gorm:"primary_key" json:"id"`
	ModifiedBy string `json:"modified_by"`
	IsDel      uint8  `json:"is_del"`
}

type CourseModel struct {
	*Model
	Title        string `json:"title"`
	Desc         string `json:"description"`
	ThumbnailURL string `json:"thumbnail_url"`
	State        uint8  `json:"state"`
}

func (CourseModel) TableName() string {

	return "courses"
}

type Permission struct {
	UserID uint32 `json:"user_id"`
	Level  uint8  `json:"permission_level"`
}

type PageContent struct {
}

type Page struct {
	Permissions PermissionsArray `json:"permissions" gorm:"type:json;default:'[]'"`
	Content     string           `json:"content"`
}

type Role int

const (
	Student Role = iota
	Professor
)

type Participant struct {
	UserID   uint32    `json:"user_id"`
	Role     Role      `json:"role"`
	LastTime time.Time `json:"last_time"`
}

/* type CourseContentModel struct {
	*Model
	CourseID     uint32        `json:"course_id"`
	Permissions  []Permission  `json:"permissions"`
	Pages        []Page        `json:"pages"`
	Participants []Participant `json:"participants"`
} */

type PermissionsArray []Permission
type PagesArray []Page
type ParticipantsArray []Participant

func (pa PermissionsArray) Value() (driver.Value, error) {
	return json.Marshal(pa)
}

func (pa *PermissionsArray) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	if err := json.Unmarshal(bytes, pa); err != nil {
		return err
	}
	return nil
}

func (pa PagesArray) Value() (driver.Value, error) {
	return json.Marshal(pa)
}

func (pa *PagesArray) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	if err := json.Unmarshal(bytes, pa); err != nil {
		return err
	}
	return nil
}

func (pa ParticipantsArray) Value() (driver.Value, error) {
	return json.Marshal(pa)
}

func (pa *ParticipantsArray) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	if err := json.Unmarshal(bytes, pa); err != nil {
		return err
	}
	return nil
}

type CourseContentModel struct {
	*Model
	CourseID     uint32            `json:"course_id"`
	Permissions  PermissionsArray  `json:"permissions" gorm:"type:json;default:'[]'"`
	Pages        PagesArray        `json:"pages" gorm:"type:json;default:'[]'"`
	Participants ParticipantsArray `json:"participants" gorm:"type:json;default:'[]'"`
}

func (CourseContentModel) TableName() string {
	return "course_contents"
}
