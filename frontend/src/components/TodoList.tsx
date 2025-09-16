import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { deleteTodo, fetchTodos, updateTodo, type Todo } from '../api/todos';

export function TodoList() {
  const qc = useQueryClient();
  const { data: todos, isLoading, isError } = useQuery({
    queryKey: ['todos'],
    queryFn: fetchTodos,
  });

  const toggleMutation = useMutation({
    mutationFn: (todo: Todo) => updateTodo(todo.id, { completed: !todo.completed }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['todos'] }),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: number) => deleteTodo(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['todos'] }),
  });

  if (isLoading) return <p>Loading...</p>;
  if (isError) return <p>Failed to load</p>;

  return (
    <ul style={{ listStyle: 'none', padding: 0 }}>
      {(todos ?? []).map((t) => (
        <li key={t.id} style={{ display: 'flex', gap: 12, alignItems: 'center', padding: '6px 0' }}>
          <input type="checkbox" checked={t.completed} onChange={() => toggleMutation.mutate(t)} />
          <span style={{ textDecoration: t.completed ? 'line-through' : 'none' }}>{t.title}</span>
          <button onClick={() => deleteMutation.mutate(t.id)} style={{ marginLeft: 'auto' }}>Delete</button>
        </li>
      ))}
    </ul>
  );
}


