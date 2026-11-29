package grund

import "testing"

func TestDelslumpBerorBaraPaFrotOchDelarna(t *testing.T) {
	a, b := NyttFro(4711), NyttFro(4711)
	a.Borja()
	b.Borja()
	b.Slump.IntN(1000) // den vanliga slumpen påverkar inte delslumpen
	if a.Delslump(0, 3, -2).Uint64() != b.Delslump(0, 3, -2).Uint64() {
		t.Fatal("samma frö och delar gav olika slump")
	}
	sett := map[uint64]bool{}
	for _, d := range [][]int64{{0, 3, -2}, {0, -2, 3}, {0, 3, -3}, {1, 3, -2}, {0, 3}} {
		v := a.Delslump(d...).Uint64()
		if sett[v] {
			t.Fatalf("delarna %v gav samma slump som andra delar", d)
		}
		sett[v] = true
	}
	c := NyttFro(4712)
	c.Borja()
	if c.Delslump(0, 3, -2).Uint64() == a.Delslump(0, 3, -2).Uint64() {
		t.Fatal("olika frön gav samma delslump")
	}
}
