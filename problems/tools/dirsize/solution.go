// Package dirsize — параллельный подсчёт размера каталога (как du -s).
//
// Каждый подкаталог обходится в своей горутине, но одновременно открыто не
// больше limit каталогов: семафор на буферизованном канале. Без ограничения
// на дереве из 100 000 каталогов программа упрётся в лимит открытых файлов.
package dirsize

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
)

// Result — итог обхода.
type Result struct {
	Bytes, Files, Dirs int64
	Errors             []error // каталоги, которые не удалось прочитать (нет прав и т.п.)
}

func Size(ctx context.Context, root string, limit int) Result {
	var (
		bytes, files, dirs atomic.Int64
		mu                 sync.Mutex
		errs               []error
		wg                 sync.WaitGroup
		sem                = make(chan struct{}, limit)
	)
	var walk func(dir string)
	walk = func(dir string) {
		defer wg.Done()
		select {
		case sem <- struct{}{}: // заняли слот
		case <-ctx.Done():
			return
		}
		entries, err := os.ReadDir(dir)
		<-sem // освобождаем слот сразу после чтения, до запуска детей — иначе deadlock на глубоком дереве
		if err != nil {
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
			return
		}
		dirs.Add(1)
		for _, e := range entries {
			switch {
			case e.IsDir():
				wg.Add(1)
				go walk(filepath.Join(dir, e.Name()))
			case e.Type().IsRegular():
				if info, err := e.Info(); err == nil {
					bytes.Add(info.Size())
					files.Add(1)
				}
			}
			// символические ссылки не обходим: можно уйти в цикл или за пределы root
		}
	}
	wg.Add(1)
	walk(root)
	wg.Wait()
	return Result{Bytes: bytes.Load(), Files: files.Load(), Dirs: dirs.Load(), Errors: errs}
}

// SizeSequential — последовательная версия через filepath.WalkDir для сравнения.
func SizeSequential(root string) (Result, error) {
	var r Result
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			r.Errors = append(r.Errors, err)
			return nil
		}
		switch {
		case d.IsDir():
			r.Dirs++
		case d.Type().IsRegular():
			if info, err := d.Info(); err == nil {
				r.Bytes += info.Size()
				r.Files++
			}
		}
		return nil
	})
	return r, err
}
