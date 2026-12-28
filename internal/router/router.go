package router

import (
	"simple-project/internal/category"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

type Response struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

//func Setup(db *sqlx.DB) *http.ServeMux {
//	mux := http.NewServeMux()
//
//	//userRepo := user.NewStaticRepository()
//	//userService := user.NewService(userRepo)
//	//userHandler := user.NewHandler(userService)
//	//
//	//mux.HandleFunc("GET /getalluser", userHandler.GetAllUser)
//	//mux.HandleFunc("GET /getuser/{id}", userHandler.GetUserById)
//	//mux.HandleFunc("POST /create", userHandler.CreateUser)
//
//	categoryRepository := category.NewCategoryRepository(db)
//	categoryService := category.NewCategoryService(categoryRepository)
//	categoryHandler := category.NewCategoryHandler(categoryService)
//
//	mux.HandleFunc("GET /categories", categoryHandler.CategoryList)
//	mux.HandleFunc("GET /category/{id}", categoryHandler.GetCategory)
//	mux.HandleFunc("POST /createcategory", categoryHandler.CreateCategory)
//
//	return mux
//}

func Setup(db *sqlx.DB) *gin.Engine {
	r := gin.Default()

	categoryRepository := category.NewCategoryRepository(db)
	categoryService := category.NewCategoryService(categoryRepository)
	categoryHandler := category.NewCategoryHandler(categoryService)

	//r.GET("/categories", categoryHandler.CategoryList)
	//r.GET("/category/{id}", categoryHandler.GetCategory)
	r.POST("/createcategory", categoryHandler.CreateCategoryV1)

	return r
}
