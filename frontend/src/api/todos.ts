import { api } from './client';

export type Todo = {
  id: number;
  title: string;
  completed: boolean;
  created_at: string;
};

export async function fetchTodos(): Promise<Todo[]> {
  const { data } = await api.get('/api/todos');
  return data;
}

export async function createTodo(title: string): Promise<Todo> {
  const { data } = await api.post('/api/todos', { title });
  return data;
}

export async function updateTodo(id: number, updates: Partial<Pick<Todo, 'title' | 'completed'>>): Promise<Todo> {
  const { data } = await api.put(`/api/todos/${id}`, updates);
  return data;
}

export async function deleteTodo(id: number): Promise<void> {
  await api.delete(`/api/todos/${id}`);
}


