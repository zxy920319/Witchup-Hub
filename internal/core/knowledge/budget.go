package knowledge

import (
	"errors"
	"math"
	"sort"
	"strings"
)

const CorpusLimit int64 = 32 << 20

var ErrCorpusBudget = errors.New("memory input budget exceeded")

type SizedManifest interface {
	Manifest
	BlobSize(string) (int64, bool)
}
type InputFile struct {
	Path      string
	Bytes     int64
	OverLimit bool
}
type InputBudget struct {
	Commit       string
	Limit, Total int64
	ByArea       map[string]int64
	Files        []InputFile
}

// MeasureInput counts all reads including skipped documents and repeated blobs.
// Paths are for trusted local administration, never project-scoped APIs.
func MeasureInput(tree SizedManifest) (InputBudget, error) {
	report := InputBudget{Commit: tree.Commit(), Limit: CorpusLimit, ByArea: map[string]int64{}}
	files := []string{"registry/projects.yaml", "registry/spaces.yaml"}
	for _, name := range tree.Paths() {
		if corpusMarkdown(name) {
			files = append(files, name)
		}
	}
	sort.Strings(files[2:])
	for _, name := range files {
		size, ok := tree.BlobSize(name)
		if !ok || size < 0 || size > math.MaxInt64-report.Total {
			return InputBudget{}, ErrDocument
		}
		area := "registry"
		if strings.HasPrefix(name, "data/") {
			parts := strings.Split(name, "/")
			area = "other"
			if len(parts) >= 3 {
				area = parts[1]
			}
			if len(parts) >= 4 && (area == "projects" || area == "spaces") {
				area += "/" + parts[2]
			}
		}
		report.ByArea[area] += size
		report.Total += size
		report.Files = append(report.Files, InputFile{name, size, report.Total > report.Limit})
	}
	if report.Total > report.Limit {
		return report, ErrCorpusBudget
	}
	return report, nil
}
