package app

import (
	"plenut-backend/pkg/errcode"
	"plenut-backend/pkg/logger"

	"github.com/gin-gonic/gin"
)

func Validation(c *gin.Context, req any, res *Response) error {
	if err := c.ShouldBind(req); err != nil {
		logger.WithTrace(c).Errorf("Error with parameters: %v", err)
		res.SendError(errcode.InvalidParams.WithDetails(err.Error()))
		return err
	}
	return nil
}
