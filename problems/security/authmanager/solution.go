// Package authmanager — LeetCode 1797. Design Authentication Manager.
//
// Токены живут timeToLive секунд. generate создаёт токен, renew продлевает
// только живой токен, countUnexpiredTokens считает живые. Токен истекает
// ровно в момент expires: renew и подсчёт в этот момент его уже не видят.
//
// Отличие от LeetCode: настоящий менеджер сессий должен не только считать,
// но и чистить истёкшие токены, иначе память растёт бесконечно. Здесь
// чистка ленивая — при подсчёте и при каждом сотом generate.
package authmanager

type AuthenticationManager struct {
	ttl     int
	expires map[string]int
	ops     int
}

func Constructor(timeToLive int) AuthenticationManager {
	return AuthenticationManager{ttl: timeToLive, expires: map[string]int{}}
}

func (m *AuthenticationManager) Generate(tokenID string, currentTime int) {
	m.expires[tokenID] = currentTime + m.ttl
	if m.ops++; m.ops%100 == 0 {
		m.cleanup(currentTime)
	}
}

func (m *AuthenticationManager) Renew(tokenID string, currentTime int) {
	if exp, ok := m.expires[tokenID]; ok && exp > currentTime {
		m.expires[tokenID] = currentTime + m.ttl
	}
}

func (m *AuthenticationManager) CountUnexpiredTokens(currentTime int) int {
	m.cleanup(currentTime)
	return len(m.expires)
}

func (m *AuthenticationManager) cleanup(now int) {
	for id, exp := range m.expires {
		if exp <= now {
			delete(m.expires, id) // удалять из map во время range в Go безопасно
		}
	}
}
