package gdtfshare

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// G4a, owner 2026-12-15 after the G4 bench sync: every built-in default name
// must match a manufacturer GDTF Share actually lists, by the sync's own
// matching rule (foldName). The names come from the real getList Benny512
// fetched on the owner's laptop (testdata/share-manufacturers_2026-11-19.txt,
// names only). On that list "Robe" and "ChromaQ" matched nothing, and
// "Martin", "Chauvet", "SGM" and "Astera" held only a few files each, while
// most were under "Martin Professional", "Chauvet Professional",
// "Chauvet DJ", "SGM Light" and "Astera LED Technology". Owner choice: follow
// both spellings; replace Robe and ChromaQ with Robe Lighting and Chroma-Q.
func TestDefaultManufacturersMatchGDTFShare(t *testing.T) {
	raw, err := os.ReadFile("testdata/share-manufacturers_2026-11-19.txt")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r", ""), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		listed[foldName(line)] = true
	}
	if len(listed) < 1000 {
		t.Fatalf("name list has %d names; expected the full GDTF Share list", len(listed))
	}
	for _, name := range DefaultManufacturers {
		if !listed[foldName(name)] {
			t.Errorf("default %q matches no manufacturer GDTF Share lists", name)
		}
	}
	want := "[Ayrton Martin Martin Professional Elation Robe Lighting Chauvet Chauvet Professional Chauvet DJ GLP Volux ADJ ACME SGM SGM Light Astera Astera LED Technology Chroma-Q ETC High End Systems]"
	if got := fmt.Sprint(DefaultManufacturers); got != want {
		t.Errorf("DefaultManufacturers =\n  %s\nwant (owner 2026-12-15)\n  %s", got, want)
	}
}
