package dao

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
