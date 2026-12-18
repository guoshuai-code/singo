package service

import (
	"singo/model"
	"singo/serializer"
)

// ArticleListService manages paginated article listing.
type ArticleListService struct {
	Page     int `form:"page" json:"page"`
	PageSize int `form:"page_size" json:"page_size"`
}

// List lists articles with pagination.
func (service *ArticleListService) List() serializer.Response {
	page := service.Page
	if page < defaultPage {
		page = defaultPage
	}

	pageSize := service.PageSize
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	total := int64(0)
	if err := model.DB.Model(&model.Article{}).Count(&total).Error; err != nil {
		return serializer.DBErr("Failed to count articles", err)
	}

	articles := make([]model.Article, 0)
	if err := model.DB.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&articles).Error; err != nil {
		return serializer.DBErr("Failed to fetch articles", err)
	}

	return serializer.BuildArticleListResponse(articles, serializer.Pagination{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	})
}
