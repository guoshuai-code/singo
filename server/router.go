package server

import (
	"os"
	"singo/api"
	"singo/middleware"

	"github.com/gin-gonic/gin"
)

// NewRouter configures routes.
func NewRouter() *gin.Engine {
	r := gin.Default()

	// Middleware. The order must not be changed.
	r.Use(middleware.Session(os.Getenv("SESSION_SECRET")))
	r.Use(middleware.Cors())
	r.Use(middleware.CurrentUser())

	// Routes
	v1 := r.Group("/api/v1")
	{
		v1.POST("ping", api.Ping)

		// User registration
		v1.POST("user/register", api.UserRegister)

		// User login
		v1.POST("user/login", api.UserLogin)

		// Public user read APIs. Static routes such as user/me take
		// precedence over the user/:id parameter route.
		v1.GET("user/:id", api.UserShow)
		v1.GET("user/detail", api.UserDetail)
		v1.GET("user/list", api.UserList)

		//文章管理模块
		//v1.POST("article/create", api.ArticleCreate)
		//v1.GET("article/list", api.ArticleList)
		//v1.GET("article/detail", api.ArticleDetail)
		//v1.POST("article/update", api.ArticleUpdate)
		//v1.DELETE("article/delete", api.ArticleDelete)

		// Routes that require login protection.
		auth := v1.Group("")
		auth.Use(middleware.AuthRequired())
		{
			// User Routing
			auth.GET("user/me", api.UserMe)
			auth.DELETE("user/logout", api.UserLogout)
		}
	}
	return r
}
