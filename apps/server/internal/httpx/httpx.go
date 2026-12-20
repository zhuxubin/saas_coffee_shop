package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"doppio/server/internal/apperr"

	"github.com/zeromicro/go-zero/core/logx"
)

// Envelope 是全部接口的统一响应结构。
type Envelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// PageData 是列表接口的统一分页结构。
type PageData struct {
	List     any   `json:"list"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

// Pagination 是解析后的分页参数。
type Pagination struct {
	Page     int
	PageSize int
	Offset   int
}

func OK(w http.ResponseWriter, data any) {
	write(w, http.StatusOK, Envelope{Code: 0, Message: "ok", Data: data})
}

func Created(w http.ResponseWriter, data any) {
	write(w, http.StatusCreated, Envelope{Code: 0, Message: "ok", Data: data})
}

// Fail 将错误映射为统一响应：业务错误按类别映射状态码，未知错误统一为 500。
func Fail(w http.ResponseWriter, err error) {
	appErr, ok := apperr.As(err)
	if !ok {
		logx.Errorf("unexpected internal error: %v", err)
		write(w, http.StatusInternalServerError, Envelope{Code: 50000, Message: "服务器内部错误"})
		return
	}

	status, code := http.StatusInternalServerError, 50000
	switch appErr.Kind {
	case apperr.KindInvalid:
		status, code = http.StatusBadRequest, 40000
	case apperr.KindUnauthorized:
		status, code = http.StatusUnauthorized, 40100
	case apperr.KindForbidden:
		status, code = http.StatusForbidden, 40300
	case apperr.KindNotFound:
		status, code = http.StatusNotFound, 40400
	case apperr.KindConflict:
		status, code = http.StatusConflict, 40900
	case apperr.KindTooManyRequests:
		status, code = http.StatusTooManyRequests, 42900
	case apperr.KindInternal:
		logx.Errorf("internal error: %v", appErr.Err)
		write(w, http.StatusInternalServerError, Envelope{Code: 50000, Message: "服务器内部错误"})
		return
	}
	write(w, status, Envelope{Code: code, Message: appErr.Message})
}

func write(w http.ResponseWriter, status int, body Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// DecodeJSON 解析请求体 JSON；空请求体或格式错误返回参数错误。
func DecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return apperr.Invalid("请求体不能为空")
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return apperr.Invalid("请求体不能为空")
		}
		return apperr.Invalid("请求参数格式错误")
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return apperr.Invalid("请求参数格式错误")
	}
	return nil
}

// ParsePagination 解析 page 与 page_size，默认 page=1、page_size=10，page_size 上限 100。
func ParsePagination(r *http.Request) (Pagination, error) {
	page, pageSize := 1, 10
	q := r.URL.Query()

	if raw := strings.TrimSpace(q.Get("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return Pagination{}, apperr.Invalid("page 必须为正整数")
		}
		page = v
	}
	if raw := strings.TrimSpace(q.Get("page_size")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > 100 {
			return Pagination{}, apperr.Invalid("page_size 必须为 1-100 的整数")
		}
		pageSize = v
	}

	return Pagination{Page: page, PageSize: pageSize, Offset: (page - 1) * pageSize}, nil
}
