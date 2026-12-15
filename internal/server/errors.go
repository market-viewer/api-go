package server

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/market-viewer/api-go/internal/apperr"
)

type errorResponse struct {
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"` // error detail, only for development
}

func NewErrorHandler(exposeDetails bool) echo.HTTPErrorHandler {
	return func(c *echo.Context, err error) {
		req := c.Request()
		ctx := req.Context()
		log := slog.With("method", req.Method, "path", req.URL.Path, "err", err)

		status, body := toResponse(err, exposeDetails)

		// log error (dont log 4xx errors)
		if status >= http.StatusInternalServerError {
			log.ErrorContext(ctx, "internal server error", "status", status)
		}

		// head doenst allow body, otherwise send the body
		if req.Method == http.MethodHead {
			err = c.NoContent(status)
		} else {
			err = c.JSON(status, body)
		}

		if err != nil {
			log.ErrorContext(ctx, "failed to write error", "write_err", err)
		}

	}
}

func toResponse(err error, exposeDetails bool) (int, errorResponse) {
	var sc echo.HTTPStatusCoder

	// unknown error -> not an custom http error -> bug in the backend
	if !errors.As(err, &sc) || sc.StatusCode() == 0 {
		body := errorResponse{Message: "internal server error"}
		if exposeDetails {
			body.Detail = err.Error()
		}

		return http.StatusInternalServerError, body
	}

	status := sc.StatusCode()
	body := errorResponse{Message: http.StatusText(status)}

	switch e := sc.(type) {
	// our custom error
	case *apperr.Error:
		body.Message = e.Message
	// some other http error occured in the app, the detail can be also send as a response
	case *echo.HTTPError:
		if e.Message != "" {
			body.Message = e.Message
		}
		if exposeDetails && e.Unwrap() != nil {
			body.Detail = e.Unwrap().Error()
		}
	}

	return status, body
}
