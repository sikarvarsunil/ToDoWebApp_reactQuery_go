package main

import (
    "database/sql"
    "encoding/json"
    "errors"
    "net/http"
    "strconv"

    "github.com/go-chi/chi/v5"
)

type Todo struct {
    ID        int64  `json:"id"`
    Title     string `json:"title"`
    Completed bool   `json:"completed"`
    CreatedAt string `json:"created_at"`
}

func listTodosHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        todos, err := listTodos(db)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        writeJSON(w, http.StatusOK, todos)
    }
}

func createTodoHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var payload struct {
            Title string `json:"title"`
        }
        if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
            http.Error(w, "invalid json", http.StatusBadRequest)
            return
        }
        if payload.Title == "" {
            http.Error(w, "title is required", http.StatusBadRequest)
            return
        }
        todo, err := createTodo(db, payload.Title)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        writeJSON(w, http.StatusCreated, todo)
    }
}

func getTodoHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        id, err := parseIDParam(r)
        if err != nil {
            http.Error(w, "invalid id", http.StatusBadRequest)
            return
        }
        todo, err := getTodo(db, id)
        if errors.Is(err, sql.ErrNoRows) {
            http.Error(w, "not found", http.StatusNotFound)
            return
        }
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        writeJSON(w, http.StatusOK, todo)
    }
}

func updateTodoHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        id, err := parseIDParam(r)
        if err != nil {
            http.Error(w, "invalid id", http.StatusBadRequest)
            return
        }
        var payload struct {
            Title     *string `json:"title"`
            Completed *bool   `json:"completed"`
        }
        if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
            http.Error(w, "invalid json", http.StatusBadRequest)
            return
        }
        todo, err := updateTodo(db, id, payload.Title, payload.Completed)
        if errors.Is(err, sql.ErrNoRows) {
            http.Error(w, "not found", http.StatusNotFound)
            return
        }
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        writeJSON(w, http.StatusOK, todo)
    }
}

func deleteTodoHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        id, err := parseIDParam(r)
        if err != nil {
            http.Error(w, "invalid id", http.StatusBadRequest)
            return
        }
        if err := deleteTodo(db, id); err != nil {
            if errors.Is(err, sql.ErrNoRows) {
                http.Error(w, "not found", http.StatusNotFound)
                return
            }
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.WriteHeader(http.StatusNoContent)
    }
}

func listTodos(db *sql.DB) ([]Todo, error) {
    rows, err := db.Query(`SELECT id, title, completed, created_at FROM todos ORDER BY id DESC`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var todos []Todo
    for rows.Next() {
        var t Todo
        if err := rows.Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt); err != nil {
            return nil, err
        }
        todos = append(todos, t)
    }
    return todos, rows.Err()
}

func createTodo(db *sql.DB, title string) (Todo, error) {
    res, err := db.Exec(`INSERT INTO todos (title, completed) VALUES (?, 0)`, title)
    if err != nil {
        return Todo{}, err
    }
    id, err := res.LastInsertId()
    if err != nil {
        return Todo{}, err
    }
    return getTodo(db, id)
}

func getTodo(db *sql.DB, id int64) (Todo, error) {
    var t Todo
    err := db.QueryRow(`SELECT id, title, completed, created_at FROM todos WHERE id = ?`, id).Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt)
    return t, err
}

func updateTodo(db *sql.DB, id int64, title *string, completed *bool) (Todo, error) {
    if title == nil && completed == nil {
        return getTodo(db, id)
    }
    // Build dynamic update
    query := "UPDATE todos SET "
    args := []any{}
    sep := ""
    if title != nil {
        query += sep + "title = ?"
        args = append(args, *title)
        sep = ", "
    }
    if completed != nil {
        query += sep + "completed = ?"
        args = append(args, *completed)
    }
    query += " WHERE id = ?"
    args = append(args, id)

    res, err := db.Exec(query, args...)
    if err != nil {
        return Todo{}, err
    }
    if n, _ := res.RowsAffected(); n == 0 {
        return Todo{}, sql.ErrNoRows
    }
    return getTodo(db, id)
}

func deleteTodo(db *sql.DB, id int64) error {
    res, err := db.Exec(`DELETE FROM todos WHERE id = ?`, id)
    if err != nil {
        return err
    }
    if n, _ := res.RowsAffected(); n == 0 {
        return sql.ErrNoRows
    }
    return nil
}

func parseIDParam(r *http.Request) (int64, error) {
    idStr := chi.URLParam(r, "id")
    return strconv.ParseInt(idStr, 10, 64)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(v)
}


