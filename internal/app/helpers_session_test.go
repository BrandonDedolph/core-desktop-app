package app

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/BrandonDedolph/core-lib/flac"
)

// Copies of core-lib/session's catalog test helpers, for this package's tests.

func artistNames(c *Catalog) []string {
	var out []string
	for _, a := range c.Artists {
		out = append(out, a.Name)
	}
	return out
}

// writeFLACAlbum writes one "Album - Artist" folder of FLACs tagged with
// genre, and returns the folder.
func writeFLACAlbum(t *testing.T, root, album, artist, genre string, n int) string {
	t.Helper()
	dir := filepath.Join(root, album+" - "+artist)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= n; i++ {
		data := flac.BuildFile(
			flac.StreamInfo{SampleRate: 44100, Channels: 2, BitsPerSample: 16, TotalSamples: uint64(44100 * (60 + i))},
			map[string]string{"artist": artist, "album": album, "title": fmt.Sprintf("%s %d", album, i),
				"tracknumber": fmt.Sprint(i), "genre": genre}, nil)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%02d - %s - %s %d.flac", i, artist, album, i)), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
