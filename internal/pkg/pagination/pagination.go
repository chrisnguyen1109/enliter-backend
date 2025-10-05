package pagination

import (
	"math"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Pagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

func New(page, limit int) Pagination {
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	return Pagination{
		Page:  page,
		Limit: limit,
	}
}

func NewFromQuery(ctx *gin.Context) Pagination {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	return New(page, limit)
}

func (p *Pagination) Offset() int {
	return (p.Page - 1) * p.Limit
}

func (p *Pagination) TotalPages(total int64) int {
	return int(math.Ceil(float64(total) / float64(p.Limit)))
}

func (p *Pagination) HasNext(total int64) bool {
	return p.Page < p.TotalPages(total)
}

func (p *Pagination) HasPrev() bool {
	return p.Page > 1
}

func (p *Pagination) NextPage(total int64) *int {
	if p.HasNext(total) {
		next := p.Page + 1
		return &next
	}

	return nil
}

func (p *Pagination) PrevPage() *int {
	if p.HasPrev() {
		prev := p.Page - 1
		return &prev
	}

	return nil
}
