// Package undergroundsystem — LeetCode 1396. Design Underground System.
package undergroundsystem

type checkIn struct {
	station string
	t       int
}

// route — составной ключ map: структуры из сравнимых полей можно использовать как ключ.
type route struct{ from, to string }

type stat struct {
	total, count int
}

type UndergroundSystem struct {
	active map[int]checkIn
	stats  map[route]stat
}

func Constructor() UndergroundSystem {
	return UndergroundSystem{active: map[int]checkIn{}, stats: map[route]stat{}}
}

func (u *UndergroundSystem) CheckIn(id int, stationName string, t int) {
	u.active[id] = checkIn{stationName, t}
}

func (u *UndergroundSystem) CheckOut(id int, stationName string, t int) {
	in := u.active[id]
	delete(u.active, id)
	r := route{in.station, stationName}
	s := u.stats[r] // нулевое значение, если ключа нет
	s.total += t - in.t
	s.count++
	u.stats[r] = s // структура в map — копия, её нужно записать обратно
}

func (u *UndergroundSystem) GetAverageTime(startStation, endStation string) float64 {
	s := u.stats[route{startStation, endStation}]
	return float64(s.total) / float64(s.count)
}
