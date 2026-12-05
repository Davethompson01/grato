
package output

import (
	"path/filepath"
	"testing"
)

func TestResolveOutputPath(t *testing.T) {
	root := filepath.Join(t.TempDir(), "my-project")

	tests := []struct {
		name       string
		customPath string
		want       string
	}{
		{
			name: "automatic output",
			want: filepath.Join(
				filepath.Dir(root),
				".grato",
				"my-project",
			),
		},
		{
			name:       "custom output",
			customPath: filepath.Join(filepath.Dir(root), "results"),
			want:       filepath.Join(filepath.Dir(root), "results"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolveOutputPath(root, tt.customPath)
			if err != nil {
				t.Fatal(err)
			}

			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRejectOutputInsideRepository(t *testing.T) {
	root := filepath.Join(t.TempDir(), "my-project")
	custom := filepath.Join(root, "results")

	_, err := ResolveOutputPath(root, custom)

	if err == nil {
		t.Fatal("expected output inside repository to be rejected")
	}
}
