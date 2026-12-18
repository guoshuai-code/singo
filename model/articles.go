package model

import "gorm.io/gorm"

type Article struct {
	gorm.Model
	UserId  int    `json:"user_id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Status  int    `json:"status" gorm:"default:0"`
}

// GetArticle gets an article by ID.
func GetArticle(ID interface{}) (Article, error) {
	var article Article
	result := DB.First(&article, ID)
	return article, result.Error
}

func (article *Article) CreateArticle() error {
	result := DB.Create(article)
	return result.Error
}

// UpdateArticle updates an article.
func (article *Article) UpdateArticle() error {
	result := DB.Save(article)
	return result.Error
}

// DeleteArticle deletes an article.
func (article *Article) DeleteArticle() error {
	result := DB.Delete(article)
	return result.Error
}
