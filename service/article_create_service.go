package service

import (
	"singo/model"
	"singo/serializer"
)

// ArticleCreateService manages article creation.
type ArticleCreateService struct {
	Title   string `form:"title" json:"title" binding:"required,min=1,max=100"`
	Content string `form:"content" json:"content" binding:"required"`
	Status  int    `form:"status" json:"status"`
}

// Create creates an article.
func (service *ArticleCreateService) Create(userID uint) serializer.Response {
	article := model.Article{
		UserId:  int(userID),
		Title:   service.Title,
		Content: service.Content,
		Status:  service.Status,
	}

	if err := article.CreateArticle(); err != nil {
		return serializer.DBErr("Failed to create article", err)
	}

	return serializer.BuildArticleResponse(article)
}
