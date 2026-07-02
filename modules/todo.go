package modules

// Todo 定义待办事项的数据模型
type Todo struct {
	ID     int    `json:"id"`
	Title  string `json:"title" binding:"required"`
	Status bool   `json:"status"`
}

// 注意：首字母大写，暴露给外部使用
var TodoList = make([]Todo, 0)
var IdCount = 1
