
package helper

import (
    "strconv"
    "github.com/labstack/echo/v4"
    "personal-library/internal/dto"
)

func BindBookFilter(c echo.Context) *dto.BookFilter {
    filter := dto.NewBookFilter()
    query := c.QueryParams()
    
    if val := query.Get("title"); val != "" {
        filter.Title = &val
    }
    if val := query.Get("author"); val != "" {
        filter.Author = &val
    }
    if val := query.Get("status"); val != "" {
        filter.Status = &val
    }
    
    if val := query.Get("rating"); val != "" {
        if rating, err := strconv.Atoi(val); err == nil {
            filter.Rating = &rating
        }
    }
    
    if val := query.Get("page"); val != "" {
        if page, err := strconv.Atoi(val); err == nil && page > 0 {
            filter.Page = page
        }
    }
    if val := query.Get("page_size"); val != "" {
        if pageSize, err := strconv.Atoi(val); err == nil && pageSize > 0 {
            filter.PageSize = pageSize
        }
    }
    if val := query.Get("sort_by"); val != "" {
        filter.SortBy = val
    }
    if val := query.Get("sort_order"); val != "" {
        filter.SortOrder = val
    }
    
    if filter.PageSize > 100 {
        filter.PageSize = 100
    }
    
    return filter
}