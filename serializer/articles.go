package serializer

import "singo/model"

type Article struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Status    int    `json:"status"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

// BuildArticle serializes an article.
func BuildArticle(article model.Article) Article {
	return Article{
		ID:        article.ID,
		Title:     article.Title,
		Content:   article.Content,
		Status:    article.Status,
		CreatedAt: article.CreatedAt.Unix(),
		UpdatedAt: article.UpdatedAt.Unix(),
	}
}

func BuildArticleResponse(article model.Article) Response {
	return Response{
		Data: BuildArticle(article),
	}

}

// ArticleList is the paginated article list payload.
type ArticleList struct {
	Articles   []Article  `json:"articles"`
	Pagination Pagination `json:"pagination"`
}

// BuildArticleListResponse serializes a paginated article list response.
func BuildArticleListResponse(articles []model.Article, pagination Pagination) Response {
	list := ArticleList{
		Articles:   make([]Article, 0, len(articles)),
		Pagination: pagination,
	}
	for _, article := range articles {
		list.Articles = append(list.Articles, BuildArticle(article))
	}
	return Response{Data: list}
}
