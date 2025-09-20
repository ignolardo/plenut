package request

import "plenut-backend/internal/dao"

type GetCourseRequest struct {
	ID    uint32 `form:"id" binding:"required,gte=1"`
	State uint8  `form:"state,default=1" binding:"oneof=0 1"`
}

type CreateCourseContentRequest struct {
	Permissions  []dao.Permission  `form:"permissions" json:"permissions"`
	Pages        []dao.Page        `form:"pages" json:"pages"`
	Participants []dao.Participant `form:"participants" json:"participants"`
}

type CreateCourseRequest struct {
	Title        string                     `form:"title" json:"title" binding:"required,min=2,max=100"`
	Desc         string                     `form:"description" json:"description" binding:"required,min=2,max=255"`
	ThumbnailURL string                     `form:"thumbnail_url" json:"thumbnail_url" binding:"required,url"`
	State        uint8                      `form:"state,default=1" json:"state" binding:"oneof=0 1"`
	Content      CreateCourseContentRequest `form:"content,default={permissions:[],pages:[],participants:[]" json:"content"`
}

type DeleteCourseRequest struct {
	ID uint32 `form:"id" binding:"required,gte=1"`
}
