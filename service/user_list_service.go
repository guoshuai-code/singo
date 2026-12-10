package service

import (
	"singo/model"
	"singo/serializer"
)

const (
	defaultPage     = 1
	defaultPageSize = 10
	maxPageSize     = 50
)

// UserListService manages paginated user listing.
type UserListService struct {
	Page     int `form:"page" json:"page"`
	PageSize int `form:"page_size" json:"page_size"`
}

type UserListService2 struct {
	Page     int `form:"page" json:"page"`
	PageSize int `form:"page_size" json:"page_size"`
}

// List lists users with pagination.
func (service *UserListService) List() serializer.Response {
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
	if err := model.DB.Model(&model.User{}).Count(&total).Error; err != nil {
		return serializer.DBErr("Failed to count users", err)
	}

	users := make([]model.User, 0)
	if err := model.DB.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error; err != nil {
		return serializer.DBErr("Failed to fetch users", err)
	}

	return serializer.BuildUserListResponse(users, serializer.Pagination{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	})
}
