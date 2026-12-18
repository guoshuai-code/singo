package api

import (
	"singo/service"

	"github.com/gin-gonic/gin"
)

// ArticleCreate handles article creation.
func ArticleCreate(c *gin.Context) {
	var service service.ArticleCreateService
	if err := c.ShouldBind(&service); err == nil {
		user := CurrentUser(c)
		res := service.Create(user.ID)
		c.JSON(200, res)
	} else {
		c.JSON(200, ErrorResponse(err))
	}
}

// ArticleList returns a paginated article list.
func ArticleList(c *gin.Context) {
	var service service.ArticleListService
	if err := c.ShouldBindQuery(&service); err == nil {
		res := service.List()
		c.JSON(200, res)
	} else {
		c.JSON(200, ErrorResponse(err))
	}
}

// ArticleDetail returns the article with the given ID.
func ArticleDetail(c *gin.Context) {
	var service service.ArticleDetailService
	if err := c.ShouldBindQuery(&service); err == nil {
		res := service.Detail()
		c.JSON(200, res)
	} else {
		c.JSON(200, ErrorResponse(err))
	}
}

// ArticleUpdate updates an article.
func ArticleUpdate(c *gin.Context) {
	var service service.ArticleUpdateService
	if err := c.ShouldBind(&service); err == nil {
		user := CurrentUser(c)
		res := service.Update(user.ID)
		c.JSON(200, res)
	} else {
		c.JSON(200, ErrorResponse(err))
	}
}

// ArticleDelete deletes an article.
func ArticleDelete(c *gin.Context) {
	var service service.ArticleDeleteService
	if err := c.ShouldBindQuery(&service); err == nil {
		user := CurrentUser(c)
		res := service.Delete(user.ID)
		c.JSON(200, res)
	} else {
		c.JSON(200, ErrorResponse(err))
	}
}
