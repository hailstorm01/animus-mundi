package sim

import (
	"os"
	"path/filepath"
	"testing"
)

// writeDeckFile writes content to dir/filename and returns its path. It is a
// copy of the helper in pkg/engine/ruletests/deck_load_test.go, which is
// unexported test code there.
func writeDeckFile(t *testing.T, dir, filename, content string) string {
	t.Helper()
	p := filepath.Join(dir, filename)
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write deck file %s: %v", p, err)
	}
	return p
}
