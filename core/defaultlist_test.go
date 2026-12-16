package core

import "testing"

// The default list is valid, blocks its feeds all week and is open on Sunday
// afternoon only.
func TestDefaultListBlocksExceptSundayAfternoon(t *testing.T) {
	p := Policy{Version: 1, Lists: []List{DefaultList("list-1")}}
	p.Normalize()
	if problems := Validate(p); len(problems) > 0 {
		t.Fatal(problems)
	}
	at := func(day, h, m int) bool { return Evaluate("www.youtube.com", p, day*1440+h*60+m).Blocked() }
	if !at(2, 1, 20) || !at(3, 10, 0) || !at(0, 14, 59) || !at(0, 17, 0) {
		t.Error("the list must block all week")
	}
	if at(0, 15, 0) || at(0, 16, 59) {
		t.Error("Sunday 15:00 to 17:00 must be open")
	}
	if IsBroad(DefaultBlocks[0]) {
		t.Error("only concrete names")
	}
}
