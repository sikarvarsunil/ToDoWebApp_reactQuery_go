import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { createTodo } from '../api/todos';

export function TodoForm() {
  const [title, setTitle] = useState('');
  const qc = useQueryClient();
  const { mutate, isPending } = useMutation({
    mutationFn: (t: string) => createTodo(t),
    onSuccess: () => {
      setTitle('');
      qc.invalidateQueries({ queryKey: ['todos'] });
    },
  });

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        if (!title.trim()) return;
        mutate(title.trim());
      }}
      style={{ display: 'flex', gap: 8 }}
    >
      <input
        value={title}
        onChange={(e) => setTitle(e.target.value)}
        placeholder="Add a todo"
        disabled={isPending}
        style={{ flex: 1 }}
      />
      <button type="submit" disabled={isPending || !title.trim()}>
        Add
      </button>
    </form>
  );
}


