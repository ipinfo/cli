package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

// Error is an error answer from the API.
type Error struct {
	// StatusCode is the HTTP status of the answer.
	StatusCode int

	// Message is the API's explanation, or the HTTP status when it gave none.
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

// IsAuthError tells whether err is the API refusing the token: unknown,
// missing, revoked or without access.
func IsAuthError(err error) bool {
	var apiErr *Error
	return errors.As(err, &apiErr) &&
		(apiErr.StatusCode == http.StatusUnauthorized ||
			apiErr.StatusCode == http.StatusForbidden)
}

func newError(res *http.Response) *Error {
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))

	return &Error{
		StatusCode: res.StatusCode,
		Message:    errorMessage(body, res.Status),
	}
}

// errorMessage reads the explanation out of an error answer. The API answers
// with {"error": "..."}, {"error": {"title": "...", "message": "..."}} or
// plain text, depending on the endpoint.
func errorMessage(body []byte, status string) string {
	var answer struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(body, &answer) == nil && len(answer.Error) > 0 {
		var text string
		if json.Unmarshal(answer.Error, &text) == nil && text != "" {
			return text
		}

		var detailed struct {
			Title   string `json:"title"`
			Message string `json:"message"`
		}
		if json.Unmarshal(answer.Error, &detailed) == nil {
			switch {
			case detailed.Title != "" && detailed.Message != "":
				return detailed.Title + ": " + detailed.Message
			case detailed.Title != "":
				return detailed.Title
			case detailed.Message != "":
				return detailed.Message
			}
		}
	}

	// Skip HTML pages, they're not readable in a terminal.
	text := strings.TrimSpace(string(body))
	if text != "" && !strings.HasPrefix(text, "<") {
		return text
	}

	return status
}
