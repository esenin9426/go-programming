//go:build !solution

// Упражнение: матрица GitHub Actions.
//
// Реализуйте Expand — то, что делает GitHub, раскрывая strategy.matrix:
//
//   - Axes — оси матрицы в порядке объявления, например
//     {Name: "os", Values: ["ubuntu", "macos"]}, {Name: "go", Values: ["1.26", "1.27"]}.
//     Результат — все сочетания; последняя ось меняется быстрее всего:
//     {os:ubuntu go:1.26}, {os:ubuntu go:1.27}, {os:macos go:1.26}, ...
//   - Exclude убирает сочетания, у которых совпадают ВСЕ ключи исключения
//     (исключение {os: macos} убирает все сочетания с macos).
//   - Include добавляется в конец как отдельные сочетания.
//   - Без осей и без Include результат пустой (nil или пустой срез).
//
// Каждое сочетание — отдельная map, изменение одной не влияет на другие.
package workflow

type Axis struct {
	Name   string
	Values []string
}

type Matrix struct {
	Axes    []Axis
	Exclude []map[string]string
	Include []map[string]string
}

func Expand(m Matrix) []map[string]string {
	panic("TODO: реализуйте")
}
