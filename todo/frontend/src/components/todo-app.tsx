"use client";

import { useEffect, useState, type FormEvent, type KeyboardEvent } from "react";
import { PlusIcon, Trash2Icon, ListTodoIcon } from "lucide-react";

import { TodoService, type Todo } from "@bindings/todo";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Separator } from "@/components/ui/separator";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";

type Filter = "all" | "active" | "done";

export default function TodoApp() {
  const [todos, setTodos] = useState<Todo[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [draft, setDraft] = useState("");
  const [filter, setFilter] = useState<Filter>("all");
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    TodoService.List()
      .then((list) => setTodos(list ?? []))
      .catch(report)
      .finally(() => setLoaded(true));
  }, []);

  function report(err: unknown) {
    setError(err instanceof Error ? err.message : String(err));
  }

  function replace(updated: Todo) {
    setTodos((list) => list.map((t) => (t.id === updated.id ? updated : t)));
  }

  async function add(e: FormEvent) {
    e.preventDefault();
    if (!draft.trim()) return;
    try {
      const todo = await TodoService.Add(draft);
      setTodos((list) => [...list, todo]);
      setDraft("");
      setError(null);
    } catch (err) {
      report(err);
    }
  }

  async function toggle(id: string) {
    try {
      replace(await TodoService.Toggle(id));
    } catch (err) {
      report(err);
    }
  }

  async function rename(id: string, title: string) {
    try {
      replace(await TodoService.Rename(id, title));
    } catch (err) {
      report(err);
    }
  }

  async function remove(id: string) {
    try {
      await TodoService.Delete(id);
      setTodos((list) => list.filter((t) => t.id !== id));
    } catch (err) {
      report(err);
    }
  }

  async function clearCompleted() {
    try {
      await TodoService.ClearCompleted();
      setTodos((list) => list.filter((t) => !t.done));
    } catch (err) {
      report(err);
    }
  }

  const remaining = todos.filter((t) => !t.done).length;
  const completed = todos.length - remaining;
  const visible = todos.filter((t) =>
    filter === "all" ? true : filter === "active" ? !t.done : t.done,
  );

  return (
    <main className="flex flex-1 justify-center p-6">
      <Card className="w-full max-w-lg self-start">
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-xl">
            <ListTodoIcon className="size-5" />
            Todo
          </CardTitle>
          <CardDescription>
            Stored by the Go backend in your config folder.
          </CardDescription>
        </CardHeader>

        <CardContent className="flex flex-col gap-4">
          <form onSubmit={add} className="flex gap-2">
            <Input
              autoFocus
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
              placeholder="What needs doing?"
              aria-label="New todo"
            />
            <Button type="submit" disabled={!draft.trim()}>
              <PlusIcon data-icon="inline-start" />
              Add
            </Button>
          </form>

          {error && (
            <p role="alert" className="text-sm text-destructive">
              {error}
            </p>
          )}

          <Tabs value={filter} onValueChange={(v) => setFilter(v as Filter)}>
            <TabsList className="w-full">
              <TabsTrigger value="all">
                All <Badge variant="secondary">{todos.length}</Badge>
              </TabsTrigger>
              <TabsTrigger value="active">
                Active <Badge variant="secondary">{remaining}</Badge>
              </TabsTrigger>
              <TabsTrigger value="done">
                Done <Badge variant="secondary">{completed}</Badge>
              </TabsTrigger>
            </TabsList>
          </Tabs>

          <ul className="flex flex-col">
            {visible.map((todo, i) => (
              <li key={todo.id}>
                {i > 0 && <Separator />}
                <TodoRow
                  todo={todo}
                  onToggle={() => toggle(todo.id)}
                  onRename={(title) => rename(todo.id, title)}
                  onDelete={() => remove(todo.id)}
                />
              </li>
            ))}
          </ul>

          {loaded && visible.length === 0 && (
            <p className="py-8 text-center text-sm text-muted-foreground">
              {todos.length === 0
                ? "Nothing here yet. Add your first todo above."
                : filter === "active"
                  ? "All done. Nice."
                  : "Nothing completed yet."}
            </p>
          )}
        </CardContent>

        {todos.length > 0 && (
          <CardFooter className="justify-between text-sm text-muted-foreground">
            <span>
              {remaining} {remaining === 1 ? "item" : "items"} left
            </span>
            <Button
              variant="ghost"
              size="sm"
              disabled={completed === 0}
              onClick={clearCompleted}
            >
              Clear completed
            </Button>
          </CardFooter>
        )}
      </Card>
    </main>
  );
}

function TodoRow({
  todo,
  onToggle,
  onRename,
  onDelete,
}: {
  todo: Todo;
  onToggle: () => void;
  onRename: (title: string) => void;
  onDelete: () => void;
}) {
  const [editing, setEditing] = useState(false);
  const [title, setTitle] = useState(todo.title);

  function commit() {
    setEditing(false);
    const next = title.trim();
    if (next && next !== todo.title) onRename(next);
    else setTitle(todo.title);
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === "Enter") commit();
    if (e.key === "Escape") {
      setTitle(todo.title);
      setEditing(false);
    }
  }

  return (
    <div className="group flex min-h-11 items-center gap-3 py-1.5">
      <Checkbox
        checked={todo.done}
        onCheckedChange={onToggle}
        aria-label={todo.done ? "Mark as not done" : "Mark as done"}
      />
      {editing ? (
        <Input
          autoFocus
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          onBlur={commit}
          onKeyDown={onKeyDown}
          aria-label="Edit todo"
          className="h-7"
        />
      ) : (
        <span
          onDoubleClick={() => setEditing(true)}
          title="Double-click to edit"
          className={
            "flex-1 truncate text-sm " +
            (todo.done ? "text-muted-foreground line-through" : "")
          }
        >
          {todo.title}
        </span>
      )}
      <Button
        variant="ghost"
        size="icon-sm"
        onClick={onDelete}
        aria-label="Delete todo"
        className="opacity-0 group-hover:opacity-100 focus-visible:opacity-100"
      >
        <Trash2Icon />
      </Button>
    </div>
  );
}
