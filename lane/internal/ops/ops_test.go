package ops

import "testing"

func TestRulePrefsDoNotOverlap(t *testing.T) {
	seen := map[int]int{}
	for table := 101; table <= 199; table++ {
		for i := 0; i < 100; i++ {
			p := rulePref(table, i)
			if p < 10000 || p >= 32766 {
				t.Fatalf("priority %d would come after the main table", p)
			}
			if o, ok := seen[p]; ok {
				t.Fatalf("priority %d is used by tables %d and %d", p, o, table)
			}
			seen[p] = table
		}
	}
}
