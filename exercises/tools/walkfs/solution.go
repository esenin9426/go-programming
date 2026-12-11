//go:build solution

package walkfs

import (
	"io/fs"
	"path"
	"strings"
)

func SizeByExt(fsys fs.FS) (map[string]int64, error) {
	sizes := map[string]int64{}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "vendor") {
				return fs.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		sizes[path.Ext(p)] += info.Size()
		return nil
	})
	return sizes, err
}
