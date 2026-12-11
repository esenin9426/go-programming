//go:build !solution

// Упражнение: поиск ближайших фрагментов для RAG.
//
//   - Cosine(a, b) — косинусная близость векторов одной длины:
//     dot(a,b) / (|a|·|b|). Для нулевого вектора — 0. Разная длина — паника
//     (это ошибка программиста, а не данных).
//   - TopK(query, docs, k) возвращает k самых похожих на query документов,
//     от самого похожего, при равенстве — в исходном порядке docs.
//     k больше числа документов — вернуть все. Срез docs не изменять.
package topk

type Doc struct {
	ID     string
	Vector []float32
}

type Hit struct {
	ID    string
	Score float64
}

func Cosine(a, b []float32) float64 {
	panic("TODO: реализуйте")
}

func TopK(query []float32, docs []Doc, k int) []Hit {
	panic("TODO: реализуйте")
}
