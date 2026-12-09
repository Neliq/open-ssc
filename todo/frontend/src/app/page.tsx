"use client";

import dynamic from "next/dynamic";

// The Wails runtime talks to the native host, so the todo app only ever
// renders in the webview, never during the static export.
const TodoApp = dynamic(() => import("@/components/todo-app"), {
  ssr: false,
  loading: () => null,
});

export default function Page() {
  return <TodoApp />;
}
