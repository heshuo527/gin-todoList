package main

import "gin-todo/routers" // 引入routes 包

func main() {
	// 1.获取配置好的Gin引擎
	r := routers.SetupRouter()

	// 2.启动服务
	r.Run(":8080")
}
