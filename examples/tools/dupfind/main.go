// Поиск одинаковых файлов в каталоге — LeetCode 609 на настоящей файловой
// системе. Конвейер из трёх стадий:
//
//  1. обход дерева и группировка по размеру: файлы разного размера не могут
//     совпадать, и большинство отсеивается без чтения;
//
//  2. хэширование SHA-256 кандидатов пулом воркеров (по числу ядер);
//
//  3. группировка по хэшу.
//
//     go run ./examples/tools/dupfind ~/Downloads
//     go run ./examples/tools/dupfind -min 1048576 ~   # только файлы от 1 МБ
package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
)

type file struct {
	path string
	size int64
}

type hashed struct {
	file
	sum string
}

func main() {
	minSize := flag.Int64("min", 1, "минимальный размер файла в байтах")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "использование: dupfind [-min байт] каталог...")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Стадия 1: по размеру.
	bySize := map[int64][]file{}
	for _, root := range flag.Args() {
		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				fmt.Fprintln(os.Stderr, "пропуск:", err)
				return nil // нет прав на каталог — идём дальше
			}
			if ctx.Err() != nil {
				return filepath.SkipAll
			}
			if !d.Type().IsRegular() { // каталоги, ссылки, сокеты — мимо
				return nil
			}
			info, err := d.Info()
			if err != nil || info.Size() < *minSize {
				return nil //nolint:nilerr // файл исчез или недоступен — пропускаем и идём дальше
			}
			bySize[info.Size()] = append(bySize[info.Size()], file{path, info.Size()})
			return nil
		})
	}
	var candidates []file
	for _, fs := range bySize {
		if len(fs) > 1 {
			candidates = append(candidates, fs...)
		}
	}

	// Стадия 2: хэшируем пулом воркеров.
	jobs := make(chan file)
	results := make(chan hashed)
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Go(func() {
			for f := range jobs {
				sum, err := hashFile(f.path)
				if err != nil {
					fmt.Fprintln(os.Stderr, "пропуск:", err)
					continue
				}
				results <- hashed{f, sum}
			}
		})
	}
	go func() {
		defer close(jobs)
		for _, f := range candidates {
			select {
			case jobs <- f:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() { wg.Wait(); close(results) }()

	// Стадия 3: по хэшу.
	byHash := map[string][]file{}
	for h := range results {
		byHash[h.sum] = append(byHash[h.sum], h.file)
	}

	var groups [][]file
	var wasted int64
	for _, g := range byHash {
		if len(g) > 1 {
			slices.SortFunc(g, func(a, b file) int { return cmp.Compare(a.path, b.path) })
			groups = append(groups, g)
			wasted += g[0].size * int64(len(g)-1)
		}
	}
	slices.SortFunc(groups, func(a, b []file) int { return cmp.Compare(b[0].size, a[0].size) }) // крупные сверху
	for _, g := range groups {
		fmt.Printf("%s × %d\n", human(g[0].size), len(g))
		for _, f := range g {
			fmt.Println("   ", f.path)
		}
	}
	fmt.Printf("\nгрупп: %d, можно освободить: %s\n", len(groups), human(wasted))
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil { // потоково: файл любого размера, память — 32 КБ
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func human(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d Б", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cБ", float64(n)/float64(div), []rune("КМГТ")[exp])
}
