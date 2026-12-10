package service

import (
	"errors"
	"singo/model"
	"singo/serializer"

	"gorm.io/gorm"
)

// UserShowService manages showing a single user.
type UserShowService struct {
	ID uint `uri:"id" binding:"required"`
}

// Show shows a user by ID.
func (service *UserShowService) Show() serializer.Response {
	user, err := model.GetUser(service.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return serializer.Response{
				Code: serializer.CodeNotFound,
				Msg:  "User not found",
			}
		}
		return serializer.DBErr("Failed to fetch user", err)
	}

	return serializer.BuildUserResponse(user)
}
