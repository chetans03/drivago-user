package response

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/chetan03/drivago-user/internal/apperror"
	"github.com/gin-gonic/gin"
)

func Fail(c *gin.Context, err error) {
	var appErr *apperror.AppError

	if errors.As(err, &appErr) {
		if appErr.HTTPStatus >= 500 {
			slog.Error("server error",
				"code", appErr.Code,
				"request_id", requestID(c),
				"err", appErr.Err,
			)
		}
		c.JSON(appErr.HTTPStatus, Envelope{
			Success: false,
			Error: &ErrorBody{
				Code:    appErr.Code,
				Message: appErr.Message,
				Details: appErr.Details,
			},
			RequestID: requestID(c),
		})
		return
	}

	slog.Error("unhandled error",
		"request_id", requestID(c),
		"err", err,
	)
	c.JSON(http.StatusInternalServerError, Envelope{
		Success: false,
		Error: &ErrorBody{
			Code:    apperror.CodeInternal,
			Message: "Something went wrong. Please try again.",
		},
		RequestID: requestID(c),
	})
}
