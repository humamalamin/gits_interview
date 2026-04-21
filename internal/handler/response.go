package handler

import (
	"math"
	"net/http"

	"gits-interview/internal/domain"
	"github.com/gin-gonic/gin"
)

func SendSuccessResponse(c *gin.Context, statusCode int, message string, data interface{}, pagination *domain.Pagination, totalData int64) {
	var meta *domain.Meta

	if pagination != nil {
		totalPage := int(math.Ceil(float64(totalData) / float64(pagination.GetLimit())))
		meta = &domain.Meta{
			TotalData: totalData,
			TotalPage: totalPage,
			Page:      pagination.GetPage(),
			Limit:     pagination.GetLimit(),
		}
	}

	response := domain.SuccessResponse{
		Data:    data,
		Meta:    meta,
		Message: message,
	}

	c.JSON(statusCode, response)
}

func SendErrorResponse(c *gin.Context, statusCode int, code, message string) {
	response := domain.ErrorResponse{
		Error: domain.ErrorDetail{
			Code:    code,
			Message: message,
		},
	}
	c.JSON(statusCode, response)
}

// HandleAppError maps a domain.AppError to the correct HTTP response.
func HandleAppError(c *gin.Context, err error) {
	if appErr, ok := domain.IsAppError(err); ok {
		var statusCode int
		switch appErr.Type {
		case domain.ErrNotFound:
			statusCode = http.StatusNotFound
		case domain.ErrConflict:
			statusCode = http.StatusConflict
		case domain.ErrValidation, domain.ErrInvalidID:
			statusCode = http.StatusBadRequest
		case domain.ErrUnauthorized:
			statusCode = http.StatusUnauthorized
		default:
			statusCode = http.StatusInternalServerError
		}
		SendErrorResponse(c, statusCode, string(appErr.Type), appErr.Message)
		return
	}

	// Fallback for unhandled/generic errors
	SendErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
}
