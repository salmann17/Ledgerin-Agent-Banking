package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

func NewError(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func BadRequest(msg string) *Error   { return NewError(http.StatusBadRequest, "bad_request", msg) }
func Unauthorized(msg string) *Error { return NewError(http.StatusUnauthorized, "unauthorized", msg) }
func Forbidden(msg string) *Error    { return NewError(http.StatusForbidden, "forbidden", msg) }
func NotFound(msg string) *Error     { return NewError(http.StatusNotFound, "not_found", msg) }
func Conflict(msg string) *Error     { return NewError(http.StatusConflict, "conflict", msg) }
func Unprocessable(msg string) *Error {
	return NewError(http.StatusUnprocessableEntity, "unprocessable", msg)
}

type Meta struct {
	Page      int   `json:"page"`
	PerPage   int   `json:"per_page"`
	Total     int64 `json:"total"`
	TotalPage int   `json:"total_page"`
}

func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func Data(w http.ResponseWriter, status int, data any) {
	JSON(w, status, map[string]any{"data": data})
}

func List(w http.ResponseWriter, data any, meta Meta, extra map[string]any) {
	body := map[string]any{"data": data, "meta": meta}
	for k, v := range extra {
		body[k] = v
	}
	JSON(w, http.StatusOK, body)
}

func Fail(w http.ResponseWriter, err error) {
	var appErr *Error
	if errors.As(err, &appErr) {
		JSON(w, appErr.Status, map[string]any{"error": appErr})
		return
	}
	JSON(w, http.StatusInternalServerError, map[string]any{
		"error": &Error{Code: "internal_error", Message: "terjadi kesalahan pada server"},
	})
}

func Decode(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return BadRequest("format request tidak valid: " + err.Error())
	}
	return nil
}

func ParseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, BadRequest("id tidak valid")
	}
	return id, nil
}

func QueryInt(r *http.Request, key string, fallback int) int {
	if v := r.URL.Query().Get(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func QueryInt64(r *http.Request, key string) *int64 {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return nil
	}
	return &n
}

func QueryString(r *http.Request, key string) *string {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return nil
	}
	return &v
}

func Pagination(r *http.Request) (page, perPage int) {
	page = QueryInt(r, "page", 1)
	if page < 1 {
		page = 1
	}
	perPage = QueryInt(r, "per_page", 15)
	switch perPage {
	case 10, 15, 25, 50:
	default:
		perPage = 15
	}
	return page, perPage
}

func BuildMeta(page, perPage int, total int64) Meta {
	totalPage := 0
	if perPage > 0 {
		totalPage = int((total + int64(perPage) - 1) / int64(perPage))
	}
	return Meta{Page: page, PerPage: perPage, Total: total, TotalPage: totalPage}
}

func QueryDate(r *http.Request, key string, loc *time.Location, endOfDay bool) (*time.Time, error) {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return nil, nil
	}
	if t, err := time.ParseInLocation("2006-01-02T15:04", v, loc); err == nil {
		return &t, nil
	}
	t, err := time.ParseInLocation("2006-01-02", v, loc)
	if err != nil {
		return nil, BadRequest(fmt.Sprintf("format tanggal %s tidak valid, gunakan YYYY-MM-DD", key))
	}
	if endOfDay {
		t = t.Add(24*time.Hour - time.Nanosecond)
	}
	return &t, nil
}
