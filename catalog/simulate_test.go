package catalog

import (
	"fmt"
	"testing"
)

func TestSimulate(t *testing.T) {
	ids := make([]int, len(snapshot))
	for i, b := range snapshot {
		ids[i] = b.ID
	}
	free := Sequential(snapshot)

	for _, n := range []int{1, 3, 8} {
		t.Run(fmt.Sprintf("%d members", n), func(t *testing.T) {
			members := make([]string, n)
			for i := range members {
				members[i] = fmt.Sprintf("m%d", i)
			}
			reg := NewRegistry(snapshot)
			outcomes := Simulate(reg, members, ids)

			if len(outcomes) != n*len(ids) {
				t.Fatalf("got %d outcomes, want %d", len(outcomes), n*len(ids))
			}
			lent := make(map[int]bool)
			for _, o := range outcomes {
				if o.Err != nil {
					continue
				}
				if lent[o.BookID] {
					t.Fatalf("book %d lent twice", o.BookID)
				}
				lent[o.BookID] = true
				if holder, _ := reg.Holder(o.BookID); holder != o.Member {
					t.Fatalf("book %d: holder %q, outcome says %q", o.BookID, holder, o.Member)
				}
			}
			s := Summarize(outcomes)
			if s.Borrowed != free || s.Rejected != n*len(ids)-free || reg.Available() != 0 {
				t.Fatalf("borrowed %d, rejected %d, available %d", s.Borrowed, s.Rejected, reg.Available())
			}
			perMember := 0
			for _, c := range s.PerMember {
				perMember += c
			}
			if perMember != free {
				t.Fatalf("per member sum %d, want %d", perMember, free)
			}
		})
	}
}
