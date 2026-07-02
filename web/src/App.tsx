import { useEffect, useState } from 'react'
import { Button } from 'antd'
import './App.css'
import { http } from './request'

// 待办事项类型
interface Todo {
  id: number
  title: string
  status: boolean
}

// API 响应类型
interface ApiResponse {
  message: string
  data: Todo[]
}

function App() {
  const [todos, setTodos] = useState<Todo[]>([])

  useEffect(() => {
    (async () => {
      await handleGet()
    })()
  }, [])

  const handleGet = async () => {
    console.log('查询');
    try {
      const res = await http.get<ApiResponse>('http://localhost:8080/api/v1/todos')
      console.log("🚀 ~ handleGet ~ data:", res)
      setTodos(res.data)
    } catch (error) {
      console.error('查询失败:', error)
    }
  }

  const handleAdd = async () => {
    console.log('增加');
    try {
      await http.post('http://localhost:8080/api/v1/todos', {
        id: 1,
        title: '你好',
        status: false
      })
      await handleGet()
    } catch (error) {
      
    }
  }

  const handleUpdate = async () => {
    try {
      await http.put(`http://localhost:8080/api/v1/todos/${1}`, {title: "111呱呱呱",status: true})
      await handleGet()
    } catch (error) {
      
    }
  }

  const handleDelete = async () => {
    try {
      await http.delete(`http://localhost:8080/api/v1/todos/${1}`, {title: "111呱呱呱",status: true})
      await handleGet()
    } catch (error) {
      
    }
  }

  return (
    <>
      <Button type='primary' style={{width: 100}} onClick={handleGet}>
        查询
      </Button>
      <br />
      <Button type='primary' style={{width: 100}} onClick={handleAdd}>
        增加
      </Button>
      <br/>
      <Button type='primary' style={{width: 100}} onClick={handleUpdate}>
        更新
      </Button>
      <Button type='primary' style={{width: 100}} onClick={handleDelete}>
        删除
      </Button>
      {
        todos?.map((todo: Todo) => {
          const { id, title, status } = todo
          return <div key={id}>
          <div>{id}</div>
          <div style={{color: status ? 'red' : 'blue'}}>{title}</div>
          <div>{status ? "是" : "否"}</div>
          </div>
        })
      }
    </>
  )
}

export default App
