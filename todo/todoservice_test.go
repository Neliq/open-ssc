package main

import (
	"path/filepath"
	"testing"
)

func TestTodoServiceLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todos.json")
	s := &TodoService{path: path}
	if err := s.load(); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Add("   "); err == nil {
		t.Fatal("expected empty title to be rejected")
	}
	a, _ := s.Add("buy milk")
	b, _ := s.Add("write tests")

	if got, _ := s.Toggle(a.ID); !got.Done {
		t.Fatal("toggle should mark done")
	}
	if got, _ := s.Rename(b.ID, " ship it "); got.Title != "ship it" {
		t.Fatalf("rename: got %q", got.Title)
	}
	if n, _ := s.ClearCompleted(); n != 1 {
		t.Fatalf("clear completed removed %d, want 1", n)
	}
	if err := s.Delete("missing"); err != ErrNotFound {
		t.Fatalf("delete missing: got %v", err)
	}

	// A fresh service reading the same file sees the persisted state.
	reloaded := &TodoService{path: path}
	if err := reloaded.load(); err != nil {
		t.Fatal(err)
	}
	list := reloaded.List()
	if len(list) != 1 || list[0].Title != "ship it" || list[0].Done {
		t.Fatalf("reloaded list = %+v", list)
	}
}
