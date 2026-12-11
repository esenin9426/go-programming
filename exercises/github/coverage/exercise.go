//go:build !solution

// Упражнение: падение покрытия в pull request.
//
// CI посчитал покрытие пакетов в main (base) и в ветке PR (head), в процентах.
// Реализуйте Drops: пакеты, где покрытие упало больше чем на tolerance
// процентных пунктов, отсортированные по величине падения (самое большое
// первым, при равенстве — по имени пакета).
//
//   - Новый пакет (есть в head, нет в base) с покрытием 0 попадает в
//     отдельный список untested, отсортированный по имени: это код без тестов.
//     Новый пакет с ненулевым покрытием не считается.
//   - Удалённые пакеты (есть только в base) не считаются.
//   - Падение ровно на tolerance допустимо.
package coverage

type Drop struct {
	Package    string
	Base, Head float64
}

// Delta — насколько упало покрытие, в процентных пунктах.
func (d Drop) Delta() float64 { return d.Base - d.Head }

func Drops(base, head map[string]float64, tolerance float64) (drops []Drop, untested []string) {
	panic("TODO: реализуйте")
}
