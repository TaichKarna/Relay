package pagination

import (
	"net/http"
	"strconv"
)

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

func NewPagination(page, pageSize int) *Pagination {
	return &Pagination{Page: page, PageSize: pageSize}
}

func (p *Pagination) GetOffset() int32 {
	return int32((p.Page - 1) * p.PageSize)
}

func (p *Pagination) GetLimit() int32 {
	return int32(p.PageSize)
}

func StringToPagination(page, pageSize string) *Pagination {
	pageInt, _ := strconv.Atoi(page)
	pageSizeInt, _ := strconv.Atoi(pageSize)
	return NewPagination(pageInt, pageSizeInt)
}

func ReqToPagination(r *http.Request) *Pagination {
	page := r.URL.Query().Get("page")
	pageSize := r.URL.Query().Get("pagesize")
	return StringToPagination(page, pageSize)
}
