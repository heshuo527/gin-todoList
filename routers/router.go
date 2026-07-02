package routers

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"gin-todo/controllers" // 引入 controllers 包
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// 跨域配置
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 注册路由
	v1 := r.Group("/api/v1")
	{
		// 调用controllers 里面的处理函数
		v1.POST("/todos", controllers.CreateTodo)
		v1.GET("/todos", controllers.GetTodos)
		v1.PUT("/todos/:id", controllers.UpdateTodo)
		v1.DELETE("/todos/:id", controllers.DeleteTodo)
	}

	return r
}
