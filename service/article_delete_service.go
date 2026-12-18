package service

import (
	"errors"
	"singo/model"
	"singo/serializer"

	"gorm.io/gorm"
)

// ArticleDeleteService manages article deletion.
type ArticleDeleteService struct {
	ID uint `form:"id" json:"id" binding:"required"`
}

// Delete deletes an article.
func (service *ArticleDeleteService) Delete(userID uint) serializer.Response {
	article, err := model.GetArticle(service.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return serializer.Response{
				Code: serializer.CodeNotFound,
				Msg:  "Article not found",
			}
		}
		return serializer.DBErr("Failed to fetch article", err)
	}

	if article.UserId != int(userID) {
		return serializer.Response{
			Code: serializer.CodeNoRightErr,
			Msg:  "No permission to delete this article",
		}
	}

	if err := article.DeleteArticle(); err != nil {
		return serializer.DBErr("Failed to delete article", err)
	}

	return serializer.Response{
		Code: 0,
		Msg:  "Article deleted",
	}
}
