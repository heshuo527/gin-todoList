package controllers

import (
	"net/http"
	"strconv"

	"gin-todo/modules"

	"github.com/gin-gonic/gin"
)

// 新增一个 Todo
func CreateTodo(c *gin.Context) {
	var newTodo modules.Todo
	if err := c.ShouldBindJSON(&newTodo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "参数错误", "detail": err.Error(),
		})
		return
	}

	newTodo.ID = modules.IdCount
	newTodo.Status = false
	modules.IdCount++

	modules.TodoList = append(modules.TodoList, newTodo)
	c.JSON(http.StatusCreated, gin.H{
		"message": "创建成功", "data": newTodo,
	})
}

// 获取列表
func GetTodos(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "获取成功", "data": modules.TodoList,
	})
}

// 更新一个 Todo 状态
func UpdateTodo(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	var updateData modules.Todo
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "参数错误",
		})
		return
	}

	for i, todo := range modules.TodoList {
		if todo.ID == id {
			modules.TodoList[i].Title = updateData.Title
			modules.TodoList[i].Status = updateData.Status
			c.JSON(http.StatusOK, gin.H{
				"message": "更新成功",
				"data":    modules.TodoList[i],
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"error": "未找到该 Todo",
	})
}

// 删除一个 todo
func DeleteTodo(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	for i, todo := range modules.TodoList {
		if todo.ID == id {
			modules.TodoList = append(modules.TodoList[:i], modules.TodoList[i+1:]...)
			c.JSON(http.StatusOK, gin.H{
				"message": "删除成功",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"error": "未找到该 Todo",
	})
}
