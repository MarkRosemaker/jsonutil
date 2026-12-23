package jsonutil_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/MarkRosemaker/jsonutil"
)

func TestWriteFile(t *testing.T) {
	t.Parallel()

	name := filepath.Join(t.TempDir(), "out.json")
	if err := jsonutil.WriteFile(name, map[string]int{"a": 1}); err != nil {
		t.Fatal(err)
	}

	got, err := jsonutil.ReadFile[map[string]int](name)
	if err != nil {
		t.Fatal(err)
	}

	if got["a"] != 1 || len(got) != 1 {
		t.Fatalf("got: %v, want: map[a:1]", got)
	}
}

func TestWriteFile_LeavesNoFileOnFailure(t *testing.T) {
	t.Parallel()

	name := filepath.Join(t.TempDir(), "out.json")

	err := jsonutil.WriteFile(name, make(chan int))
	if err == nil {
		t.Fatal("expected error")
	}

	if _, statErr := os.Stat(name); !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("want no file, got: %v", statErr)
	}
}

func TestWriteFile_KeepsTheOldFileOnFailure(t *testing.T) {
	t.Parallel()

	name := filepath.Join(t.TempDir(), "out.json")
	if err := jsonutil.WriteFile(name, map[string]int{"a": 1}); err != nil {
		t.Fatal(err)
	}

	// the first member is written before the second one fails
	if err := jsonutil.WriteFile(name, []any{1, make(chan int)}); err == nil {
		t.Fatal("expected error")
	}

	got, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}

	if want := `{"a":1}`; string(got) != want {
		t.Fatalf("got: %s, want: %s", got, want)
	}
}

func TestReadFile_Errors(t *testing.T) {
	t.Parallel()

	name := filepath.Join(t.TempDir(), "in.json")
	if _, err := jsonutil.ReadFile[int](name); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("want: %v, got: %v", fs.ErrNotExist, err)
	}

	if err := os.WriteFile(name, []byte(`{"a":`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := jsonutil.ReadFile[map[string]int](name); err == nil {
		t.Fatal("expected error")
	}
}
