package entity

type CourseEntity struct {
	ID           uint32 `json:"id"`
	Title        string `json:"title"`
	Desc         string `json:"description"`
	ThumbnailURL string `json:"thumbnail_url"`
	State        uint8  `json:"state"`
	ModifiedBy   string `json:"modified_by"`
	IsDel        uint8  `json:"is_del"`
}
