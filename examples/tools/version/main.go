// Версия программы, вшитая при сборке. Два источника:
//
//  1. -ldflags "-X main.version=..." — подставить строку в переменную при сборке;
//
//  2. debug.ReadBuildInfo — то, что Go записывает в бинарник сам: версия Go,
//     коммит, время коммита, «грязное» ли было дерево, флаги сборки.
//
//     go build -o bin/version -ldflags "-X main.version=1.2.0" ./examples/tools/version
//     ./bin/version
//     go version -m bin/version        # та же информация снаружи, без запуска
package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

var version = "dev" // перезаписывается через -ldflags при сборке релиза

func main() {
	fmt.Printf("версия:   %s\n", version)
	fmt.Printf("Go:       %s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	fmt.Printf("модуль:   %s %s\n", info.Main.Path, info.Main.Version)
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision", "vcs.time", "vcs.modified", "CGO_ENABLED", "GOARCH", "GOOS", "-trimpath", "-ldflags":
			fmt.Printf("%-9s %s\n", s.Key+":", s.Value)
		}
	}
}
