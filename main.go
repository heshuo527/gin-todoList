package main

import (
	"net/http"
	"strconv"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// todo 定义待办事项的数据模型
type Todo struct {
	ID     int    `json:"id"`
	Title  string `json:"title" binding:"required"` // binding:"required" 表示接受请求时该字段必填
	Status bool   `json:"status"`
}

// 模拟数据库和自增 ID
var todoList = make([]Todo, 0)
var idCounter = 1

func main() {
	// 1. 初始化 GIn 引擎
	r := gin.Default()

	// 配置 CORS 中间件，允许所有来源访问
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true, // 允许所有来源跨域 (开发环境方便，生产环境建议改成指定域名)
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))
	v1 := r.Group("/api/v1")
	{
		v1.POST("todos", createTodo)        // 增
		v1.GET("todos", getTodo)            // 查询
		v1.PUT("/todos/:id", updateTodo)    // 修改
		v1.DELETE("/todos/:id", deleteTodo) // 删
	}

	// 启动服务。监听8080端口
	r.Run(":8080")
}

// 新增todo
func createTodo(c *gin.Context) {
	var newTodo Todo
	// ShouldBindJSON. 会自动将传过来的JSON数据解析到newTodo结构体中
	if err := c.ShouldBindJSON(&newTodo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误，请检查是否包含 title"})
		return
	}

	// 分配ID并保存
	newTodo.ID = idCounter
	newTodo.Status = false // 默认未完成
	idCounter++

	todoList = append(todoList, newTodo)

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建成功",
		"data":    newTodo,
	})
}

// 查询所有todo
func getTodo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "获取成功",
		"data":    todoList,
	})
}

// 更新一个todo状态(ID)
func updateTodo(c *gin.Context) {
	// 获取URL中的id参数  并转化为整数
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的 ID 格式",
		})
		return
	}

	// 接收更新的数据
	var updateData Todo
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "参数错误",
		})
		return
	}

	// 遍历查找并更新
	for i, todo := range todoList {
		if todo.ID == id {
			todoList[i].Title = updateData.Title
			todoList[i].Status = updateData.Status
			c.JSON(http.StatusOK, gin.H{
				"message": "更新成功", "data": todoList[i],
			})
			return
		}
	}

	// 未找到对应的 todo
	c.JSON(http.StatusNotFound, gin.H{
		"error": "未找到对应的待办事项",
	})
}

// 删除一个todo(根据ID)
func deleteTodo(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "无效的ID格式",
		})
		return
	}

	// 遍历查找并删除
	for i, todo := range todoList {
		if todo.ID == id {
			// go语言删除切片元素的经典写法
			todoList = append(todoList[:i], todoList[i+1:]...)
			c.JSON(http.StatusOK, gin.H{
				"message": "删除成功",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "未找到该 Todo",
	})
}
