package undergroundsystem

import "testing"

func TestUnderground(t *testing.T) {
	u := Constructor()
	u.CheckIn(45, "Leyton", 3)
	u.CheckIn(32, "Paradise", 8)
	u.CheckIn(27, "Leyton", 10)
	u.CheckOut(45, "Waterloo", 15)
	u.CheckOut(27, "Waterloo", 20)
	u.CheckOut(32, "Cambridge", 22)
	if got := u.GetAverageTime("Paradise", "Cambridge"); got != 14 {
		t.Fatalf("got %v", got)
	}
	if got := u.GetAverageTime("Leyton", "Waterloo"); got != 11 {
		t.Fatalf("got %v", got)
	}
}
