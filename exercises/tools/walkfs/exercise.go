//go:build !solution

// Упражнение: обход файловой системы.
//
// SizeByExt обходит fsys (любую fs.FS: os.DirFS, embed.FS, fstest.MapFS)
// и для каждого расширения файла (".go", ".md"; без расширения — "")
// возвращает суммарный размер файлов. Каталоги с именем, начинающимся с
// точки (".git"), и каталог "vendor" пропускаются целиком (fs.SkipDir).
// Используйте fs.WalkDir и d.Info().
package walkfs

import "io/fs"

func SizeByExt(fsys fs.FS) (map[string]int64, error) {
	panic("TODO: реализуйте")
}
