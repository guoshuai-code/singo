package service

import (
	"errors"
	"singo/model"
	"singo/serializer"

	"gorm.io/gorm"
)

// ArticleDetailService manages showing a single article.
type ArticleDetailService struct {
	ID uint `form:"id" json:"id" binding:"required"`
}

// Detail shows an article by ID.
func (service *ArticleDetailService) Detail() serializer.Response {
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

	return serializer.BuildArticleResponse(article)
}
