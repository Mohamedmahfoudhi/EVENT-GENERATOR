package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"instantevent/internal/platform/i18n"
	"instantevent/internal/platform/identity"
)

// Response wrappers. They are exported so that the OpenAPI generator can describe them.
type (
	Data[T any] struct {
		Data T `json:"data"`
	}
	Page[T any] struct {
		Data []T  `json:"data"`
		Meta Meta `json:"meta"`
	}
	Meta struct {
		Page    int   `json:"page"`
		PerPage int   `json:"per_page"`
		Total   int64 `json:"total"`
	}
	ErrorBody struct {
		Error ErrorDetail `json:"error"`
	}
	ErrorDetail struct {
		Code      string       `json:"code"`
		Message   string       `json:"message"`
		Fields    []FieldError `json:"fields,omitempty"`
		RequestID string       `json:"request_id"`
	}
)

// HandlerFunc is a Gin handler that returns its error instead of writing it.
type HandlerFunc func(*gin.Context) error

// Handle adapts a HandlerFunc and turns errors into the standard error response.
func Handle(fn HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := fn(c); err != nil {
			Fail(c, err)
		}
	}
}

// Fail aborts the request with the standard error response. Unknown errors are logged, not exposed.
func Fail(c *gin.Context, err error) {
	ctx := c.Request.Context()
	var e *Error
	if !errors.As(err, &e) {
		slog.ErrorContext(ctx, "request failed", "error", err, "route", c.FullPath())
		e = NewError(http.StatusInternalServerError, "internal_error", "Something went wrong on our side.")
	}
	if e.RetryAfter > 0 {
		c.Header("Retry-After", strconv.Itoa(int(math.Ceil(e.RetryAfter.Seconds()))))
	}
	c.AbortWithStatusJSON(e.Status, ErrorBody{ErrorDetail{
		Code: e.Code, Message: e.Message, Fields: e.Fields, RequestID: identity.RequestFrom(ctx).ID,
	}})
}

func OK[T any](c *gin.Context, v T) error {
	c.JSON(http.StatusOK, Data[T]{v})
	return nil
}

func Created[T any](c *gin.Context, v T) error {
	c.JSON(http.StatusCreated, Data[T]{v})
	return nil
}

func NoContent(c *gin.Context) error {
	c.Status(http.StatusNoContent)
	return nil
}

func List[T any](c *gin.Context, items []T, p Pagination, total int64) error {
	if items == nil {
		items = []T{}
	}
	c.JSON(http.StatusOK, Page[T]{Data: items, Meta: Meta{p.Page, p.PerPage, total}})
	return nil
}

var phonePattern = regexp.MustCompile(`^\+?[0-9][0-9 ()./-]{5,23}$`)

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		return name
	})
	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	must(v.RegisterValidation("phone", func(fl validator.FieldLevel) bool {
		return phonePattern.MatchString(fl.Field().String())
	}))
	must(v.RegisterValidation("notblank", func(fl validator.FieldLevel) bool {
		return strings.TrimSpace(fl.Field().String()) != ""
	}))
	// "loc=120" accepts translations in supported languages, of at most 120 characters each.
	must(v.RegisterValidation("loc", func(fl validator.FieldLevel) bool {
		t, ok := fl.Field().Interface().(i18n.Text)
		limit, err := strconv.Atoi(fl.Param())
		return ok && err == nil && t.Valid(limit)
	}))
	return v
}

// BindJSON decodes and validates the body. Unknown fields are rejected.
func BindJSON(c *gin.Context, dst any) error {
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if tooLarge(err) {
			return NewError(http.StatusRequestEntityTooLarge, "body_too_large", "The request body is too large.")
		}
		return BadRequest("invalid_json", "The request body is not valid JSON for this endpoint.")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return BadRequest("invalid_json", "The request body must contain a single JSON object.")
	}
	return Validate(dst)
}

func Validate(v any) error {
	err := validate.Struct(v)
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return err
	}
	fields := make([]FieldError, len(verrs))
	for i, fe := range verrs {
		fields[i] = FieldError{Field: fieldPath(fe.Namespace()), Code: fe.Tag(), Param: fe.Param()}
	}
	return Invalid(fields...)
}

// fieldPath drops the struct name: "Request.items[0].name" becomes "items[0].name".
func fieldPath(namespace string) string {
	_, path, _ := strings.Cut(namespace, ".")
	// Embedded structs have no JSON name, so their Go name appears although clients never see it.
	parts := slices.DeleteFunc(strings.Split(path, "."), func(p string) bool { return p != "" && unicode.IsUpper(rune(p[0])) })
	return strings.Join(parts, ".")
}

func tooLarge(err error) bool {
	var e *http.MaxBytesError
	return errors.As(err, &e)
}

// PathID parses a UUID path parameter. A malformed ID cannot exist, so it is a 404.
func PathID(c *gin.Context, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		return uuid.Nil, ErrNotFound
	}
	return id, nil
}

type Pagination struct{ Page, PerPage int }

func BindPagination(c *gin.Context) (Pagination, error) {
	p := Pagination{Page: 1, PerPage: 20}
	for _, q := range []struct {
		name string
		dst  *int
		max  int
	}{{"page", &p.Page, 1_000_000}, {"per_page", &p.PerPage, 100}} {
		raw := c.Query(q.name)
		if raw == "" {
			continue
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > q.max {
			return p, Invalid(FieldError{Field: q.name, Code: "range", Param: "1-" + strconv.Itoa(q.max)})
		}
		*q.dst = n
	}
	return p, nil
}

// Search reads the q parameter, cut to a reasonable length.
func Search(c *gin.Context) string {
	q := []rune(strings.TrimSpace(strings.ToValidUTF8(c.Query("q"), "")))
	return string(q[:min(len(q), 100)])
}
