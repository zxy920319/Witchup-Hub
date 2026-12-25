package private

import (
	"errors"
	"io/fs"
	"os"

	"github.com/zxy920319/WuMode-Hub/internal/core/recovery"
)

// Inspect binds metadata checks to a trusted, already opened directory grant.
// No file contents or absolute paths are returned to a caller.
func Inspect(root *os.Root) func(string) (recovery.Observation, error) {
	return func(path string) (recovery.Observation, error) {
		info, err := root.Stat(path)
		if errors.Is(err, fs.ErrNotExist) {
			return recovery.Observation{}, nil
		}
		if err != nil {
			return recovery.Observation{}, err
		}
		if !info.Mode().IsRegular() {
			return recovery.Observation{}, fs.ErrPermission
		}
		return recovery.Observation{Found: true, Size: info.Size(), Modified: info.ModTime()}, nil
	}
}
