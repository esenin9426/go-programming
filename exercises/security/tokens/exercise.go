//go:build !solution

// Упражнение: API-ключи.
//
// Реализуйте выдачу и проверку API-ключей так, как это делают Stripe и GitHub:
//
//   - NewKey() возвращает ключ вида "sk_" + 32 случайных байта в base64url
//     без паддинга (используйте crypto/rand, а не math/rand) и его хэш для
//     хранения в базе: hex(sha256(ключ)). Сам ключ показывают пользователю
//     один раз и не хранят.
//   - Store.Check(key) ищет ключ по хэшу и возвращает владельца. Ключ без
//     префикса "sk_" отклоняется сразу, без обращения к хранилищу.
//     Хэши сравниваются за постоянное время (crypto/subtle).
package tokens

type Store struct {
	// Hashes — хэш ключа → владелец, как в таблице базы данных.
	Hashes map[string]string
}

func NewKey() (key, hash string) {
	panic("TODO: реализуйте")
}

func (s *Store) Check(key string) (owner string, ok bool) {
	panic("TODO: реализуйте")
}
