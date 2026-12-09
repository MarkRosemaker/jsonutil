package jsonutil_test

import (
	"encoding/json/jsontext"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/MarkRosemaker/jsonutil"
)

var errMarshal = errors.New("cannot marshal")

// removesItself fails to marshal after removing the file it is written to,
// so that WriteFile's own removal of that file fails too.
type removesItself struct{ name string }

func (r removesItself) MarshalJSONTo(*jsontext.Encoder) error {
	if err := os.Remove(r.name); err != nil {
		return err
	}

	return errMarshal
}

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

func TestWriteFile_RemovesWhatFailed(t *testing.T) {
	t.Parallel()

	name := filepath.Join(t.TempDir(), "out.json")

	err := jsonutil.WriteFile(name, make(chan int))
	if err == nil {
		t.Fatal("expected error")
	}

	if _, statErr := os.Stat(name); !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("want the file removed, got: %v", statErr)
	}
}

func TestWriteFile_ReportsWhatCouldNotBeRemoved(t *testing.T) {
	t.Parallel()

	name := filepath.Join(t.TempDir(), "out.json")

	err := jsonutil.WriteFile(name, removesItself{name})
	if !errors.Is(err, errMarshal) {
		t.Fatalf("want the marshal error, got: %v", err)
	}

	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("want the error removing the file, got: %v", err)
	}
}
