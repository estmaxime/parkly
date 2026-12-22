package httpserver

import (
	"errors"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/httperror"
	"github.com/estmaxime/parkly/services/shared/logger"
)

const internalDetail = "Something went wrong on our side. Try again later."

// Mapped is the status a service gives one of its errors, and the detail
// shown to the client. Detail must never carry internal error text.
type Mapped struct {
	Status int
	Detail string
}

// ErrorMapper translates a service's own error. It returns false for errors
// it doesn't know, which become 500.
type ErrorMapper func(err error) (Mapped, bool)

// ErrorHandler is the Echo error handler of every service. Handlers return
// plain errors and it answers with Problem Details:
//   - a request that fails the spec's validation gets 400 with the reason;
//   - an *echo.HTTPError (parameter binding, unknown route, 405, body too
//     large) keeps its status;
//   - anything else goes through mapErr, and is 500 if mapErr doesn't know it.
//
// 5xx answers are logged at error level with the cause, 4xx at warn.
func ErrorHandler(base *zap.Logger, mapErr ErrorMapper) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}

		result := classify(err, mapErr)

		l, ok := logger.FromCtx(c.Request().Context())
		if !ok {
			l = base
		}

		fields := []zap.Field{
			zap.Error(err),
			zap.Int("status", result.status),
			zap.String("method", c.Request().Method),
			zap.String("route", c.Path()),
		}
		if result.status >= http.StatusInternalServerError {
			l.Error("request failed", fields...)
		} else {
			l.Warn("request rejected", fields...)
		}

		if werr := httperror.Write(c, result.status, result.detail); werr != nil {
			l.Error("write error response", zap.Error(werr))
		}
	}
}

// answer is the status and client-facing detail of an error response.
type answer struct {
	status int
	detail string
}

// classify returns the answer for err.
func classify(err error, mapErr ErrorMapper) answer {
	var reqErr *openapi3filter.RequestError
	if errors.As(err, &reqErr) {
		return answer{status: http.StatusBadRequest, detail: reqErr.Error()}
	}

	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		if httpErr.Code >= http.StatusInternalServerError {
			return answer{status: httpErr.Code, detail: internalDetail}
		}

		return answer{status: httpErr.Code, detail: httpErrorDetail(httpErr)}
	}

	if mapErr != nil {
		if mapped, ok := mapErr(err); ok {
			return answer{status: mapped.Status, detail: mapped.Detail}
		}
	}

	return answer{status: http.StatusInternalServerError, detail: internalDetail}
}

func httpErrorDetail(httpErr *echo.HTTPError) string {
	switch msg := httpErr.Message.(type) {
	case string:
		return msg
	case error:
		return msg.Error()
	default:
		return http.StatusText(httpErr.Code)
	}
}
