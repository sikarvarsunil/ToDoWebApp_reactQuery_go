import './App.css'
import { TodoForm } from './components/TodoForm'
import { TodoList } from './components/TodoList'

function App() {
  return (
    <div style={{ maxWidth: 640, margin: '40px auto', padding: 16 }}>
      <h1>Todos</h1>
      <TodoForm />
      <div style={{ marginTop: 16 }}>
        <TodoList />
      </div>
    </div>
  )
}

export default App
