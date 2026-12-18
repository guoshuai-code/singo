package service

import (
	"errors"
	"singo/model"
	"singo/serializer"

	"gorm.io/gorm"
)

// ArticleUpdateService manages article updates.
type ArticleUpdateService struct {
	ID      uint   `form:"id" json:"id" binding:"required"`
	Title   string `form:"title" json:"title" binding:"required,min=1,max=100"`
	Content string `form:"content" json:"content" binding:"required"`
	Status  int    `form:"status" json:"status"`
}

// Update updates an article.
func (service *ArticleUpdateService) Update(userID uint) serializer.Response {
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
			Msg:  "No permission to update this article",
		}
	}

	article.Title = service.Title
	article.Content = service.Content
	article.Status = service.Status

	if err := article.UpdateArticle(); err != nil {
		return serializer.DBErr("Failed to update article", err)
	}

	return serializer.BuildArticleResponse(article)
}
