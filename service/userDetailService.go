package service

import (
	"singo/model"
	"singo/serializer"
)

type UserDetailService struct {
	ID uint `form:"id" uri:"id" binding:"required" example:"1" json:"id"`
}

func (service *UserDetailService) DetailById() serializer.Response {
	user, err := model.DetailById(service.ID)
	if err != nil {
		return serializer.DBErr("Failed to get user detail", err)
	}
	return serializer.BuildUserResponse(user)
}
