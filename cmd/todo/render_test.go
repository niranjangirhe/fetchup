package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Render has one Blueprint per region: render.yaml for Singapore, and
// infra/<region>/render.yaml. Only the region and the service's name may differ.
func TestRenderRegions(t *testing.T) {
	read := func(path string) string {
		b, err := os.ReadFile(filepath.Join("..", "..", path))
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
			if !strings.HasPrefix(line, "#") {
				lines = append(lines, line)
			}
		}
		return strings.Join(lines, "\n")
	}
	main := read("render.yaml")
	for _, region := range []string{"frankfurt", "ohio", "oregon", "virginia"} {
		want := strings.Replace(main, "name: fetchup-web\n", "name: fetchup-web-"+region+"\n", 1)
		want = strings.Replace(want, "region: singapore ", "region: "+region+" ", 1)
		if got := read("infra/" + region + "/render.yaml"); got != want {
			t.Errorf("infra/%s/render.yaml differs from render.yaml:\n%s\nwant:\n%s", region, got, want)
		}
	}
}
