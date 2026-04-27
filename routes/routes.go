package routes

import (
	"yunnan-fengsu/controllers"
	"yunnan-fengsu/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.SetFuncMap(middleware.GetTemplateFuncMap())

	r.Static("/static", "./static")
	r.Static("/uploads", "./uploads")

	r.LoadHTMLGlob("templates/**/*")

	userController := &controllers.UserController{}
	customController := &controllers.CustomController{}
	commentController := &controllers.CommentController{}
	ratingController := &controllers.RatingController{}
	eventController := &controllers.EventController{}
	adminController := &controllers.AdminController{}

	r.GET("/", customController.Index)
	r.GET("/category/:slug", customController.ListByCategory)
	r.GET("/custom/:slug", customController.Show)
	r.GET("/search", customController.Search)
	r.GET("/events", eventController.Index)
	r.GET("/events/:id", eventController.Show)
	r.GET("/api/events/calendar", eventController.CalendarData)

	r.GET("/register", userController.ShowRegister)
	r.POST("/register", userController.Register)
	r.GET("/login", userController.ShowLogin)
	r.POST("/login", userController.Login)
	r.GET("/logout", userController.Logout)

	auth := r.Group("")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.GET("/profile", userController.ShowProfile)
		auth.POST("/profile", userController.UpdateProfile)
		auth.POST("/profile/password", userController.UpdatePassword)

		auth.POST("/custom/:id/comment", commentController.Create)
		auth.POST("/comment/:id/reply", commentController.Reply)
		auth.POST("/custom/:id/rating", ratingController.Create)
	}

	admin := r.Group("/admin")
	admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
	{
		admin.GET("", adminController.Dashboard)

		admin.GET("/customs", adminController.ListCustoms)
		admin.GET("/customs/create", adminController.ShowCreateCustom)
		admin.POST("/customs", adminController.CreateCustom)
		admin.GET("/customs/:id/edit", adminController.ShowEditCustom)
		admin.POST("/customs/:id", adminController.UpdateCustom)
		admin.POST("/customs/:id/delete", adminController.DeleteCustom)

		admin.GET("/categories", adminController.ListCategories)
		admin.GET("/categories/create", adminController.ShowCreateCategory)
		admin.POST("/categories", adminController.CreateCategory)
		admin.GET("/categories/:id/edit", adminController.ShowEditCategory)
		admin.POST("/categories/:id", adminController.UpdateCategory)
		admin.POST("/categories/:id/delete", adminController.DeleteCategory)

		admin.GET("/comments", adminController.ListComments)
		admin.POST("/comments/:id/approve", adminController.ApproveComment)
		admin.POST("/comments/:id/reject", adminController.RejectComment)
		admin.POST("/comments/:id/delete", adminController.DeleteComment)

		admin.GET("/events", adminController.ListEvents)
		admin.GET("/events/create", adminController.ShowCreateEvent)
		admin.POST("/events", adminController.CreateEvent)
		admin.GET("/events/:id/edit", adminController.ShowEditEvent)
		admin.POST("/events/:id", adminController.UpdateEvent)
		admin.POST("/events/:id/delete", adminController.DeleteEvent)
	}

	return r
}
