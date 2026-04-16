package api

import (
	"mini-s3/internal/model"

	"github.com/gin-gonic/gin"
)

// SuccessResponse 成功响应
type SuccessResponse struct {
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// Success 返回成功响应
func Success(c *gin.Context, code int, message string, data interface{}) {
	c.JSON(code, SuccessResponse{
		Message: message,
		Data:    data,
	})
}

// Error 返回错误响应
func Error(c *gin.Context, code int, err error) {
	resp := ErrorResponse{
		Error: err.Error(),
	}

	// 根据错误类型设置错误码
	switch err {
	case model.ErrBucketNotFound:
		resp.Code = "BucketNotFound"
		resp.Message = "The specified bucket does not exist"
	case model.ErrBucketAlreadyExists:
		resp.Code = "BucketAlreadyExists"
		resp.Message = "The bucket you tried to create already exists"
	case model.ErrObjectNotFound:
		resp.Code = "ObjectNotFound"
		resp.Message = "The specified object does not exist"
	default:
		resp.Code = "InternalError"
		resp.Message = "An internal error occurred"
	}

	c.JSON(code, resp)
}
