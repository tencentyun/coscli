package util

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFormatUploadDirectorySeparators(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "src")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	native := dir + string(filepath.Separator)
	for _, tc := range []struct {
		name, source, object string
	}{
		{"native separator", native, "dest/"},
		{"forward slash", filepath.ToSlash(native), "dest/"},
		{"mixed separators", dir + "/", "dest/"},
		{"no trailing separator", dir, "dest/src/"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			local := &FileUrl{urlStr: tc.source}
			remote := &CosUrl{Bucket: "bucket", Object: "dest/"}
			fo := &FileOperations{Operation: Operation{Recursive: true}}
			if err := FormatUploadPath(local, remote, fo); err != nil {
				t.Fatal(err)
			}
			if remote.Object != tc.object || local.ToString() != native {
				t.Fatalf("got %q -> %q, want %q -> %q", local.ToString(), remote.Object, native, tc.object)
			}
		})
	}
}
