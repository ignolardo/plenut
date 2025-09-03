package app

import (
	"net/http"
	"plenut-backend/pkg/errcode"

	"github.com/gin-gonic/gin"
)

type Response struct {
	c *gin.Context
}

type ResponseSuccess struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

func NewResponse(c *gin.Context) *Response {
	return &Response{c}
}

func (r *Response) Send(data any) {
	if data == nil {
		data = gin.H{}
	}

	r.c.JSON(http.StatusOK, &ResponseSuccess{
		Code: 0,
		Msg:  "Everything is fine",
		Data: data,
	})
}

func (r *Response) SendError(err *errcode.Error) {
	r.c.JSON(err.Status, err)
}
