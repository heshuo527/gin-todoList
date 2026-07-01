import { useState } from 'react'
import { Button } from 'antd'
import './App.css'
import { http } from './request'


interface DataProps {
  id: number
  title: string
  status: boolean
}

function App() {
  const [count, setCount] = useState<{data: DataProps}>([])

  const handleGet = async () => {
    console.log('查询');
    try {
      const res = await http.get('http://localhost:8080/api/v1/todos', {})
      console.log("🚀 ~ handleGet ~ data:", res)
      setCount([count, ...res.data])
    } catch (error) {
      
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
      await http.put(`http://localhost:8080/api/v1/todos/${3}`, {title: "111呱呱呱",status: true})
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
        count?.map(({id, title, status}) => {
          return <>
          <div>{id}</div>
          <div style={{color: `${status ? 'red' : 'blue'}`}}>{title}</div>
          <div>{status ? "是" : "否"}</div>
          </>
        })
      }
    </>
  )
}

export default App
