package files

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFindBookDataFileIds(t *testing.T) {
	dir := t.TempDir()

	files := []string{"1.json", "45.json", "BookNames.json", "allBooks.json", "notes.txt"}
	for _, name := range files {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("{}"), 0644); err != nil {
			t.Fatalf("failed to create test file %q: %v", path, err)
		}
	}

	nestedDir := filepath.Join(dir, "Ingredients")
	if err := os.Mkdir(nestedDir, 0755); err != nil {
		t.Fatalf("failed to create nested directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nestedDir, "2.json"), []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to create nested test file: %v", err)
	}

	got := FindBookDataFileIds(dir)
	want := []int{1, 45}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FindBookDataFileIds() = %v, want %v", got, want)
	}
}
