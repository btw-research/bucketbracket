package bucketbracket

import (
	"math/big"
	"sort"
)

type span struct {
	seq        band
	start, end uint64
	mid        *fraction
	lt, le     uint64
}

type element func(band, uint64) *fraction

// selectRank finds the zero-based rank k in the union of sorted virtual
// lists. Only called on finite endpoints. A weighted median of list
// midpoints eliminates at least a quarter of remaining ranks per round.
func selectRank(bands []band, k uint64, at element) *big.Rat {
	v := make([]span, len(bands))
	for i, b := range bands {
		v[i] = span{seq: b, end: b.n}
	}
	for len(v) > 1 {
		var size uint64
		for i := range v {
			s := &v[i]
			size += s.end - s.start
			s.mid = at(s.seq, s.start+(s.end-s.start)/2)
		}
		sort.Slice(v, func(i, j int) bool { return v[i].mid.cmp(v[j].mid) < 0 })
		var pivot *fraction
		half := size / 2
		for _, s := range v {
			if s.end-s.start > half {
				pivot = s.mid
				break
			}
			half -= s.end - s.start
		}
		var lt, le uint64
		for i := range v {
			s := &v[i]
			s.lt = s.search(at, pivot, false, s.start)
			s.le = s.search(at, pivot, true, s.lt)
			lt += s.lt - s.start
			le += s.le - s.start
		}
		if lt <= k && k < le {
			return pivot.rat()
		}
		keep := v[:0]
		for _, s := range v {
			if k < lt {
				s.end = s.lt
			} else {
				s.start = s.le
			}
			if s.start < s.end {
				keep = append(keep, s)
			}
		}
		if k >= le {
			k -= le
		}
		v = keep
	}
	return at(v[0].seq, v[0].start+k).rat()
}

func (s span) search(at element, key *fraction, strict bool, lo uint64) uint64 {
	hi := s.end
	for lo < hi {
		m := lo + (hi-lo)/2
		c := at(s.seq, m).cmp(key)
		if c < 0 || strict && c == 0 {
			lo = m + 1
		} else {
			hi = m
		}
	}
	return lo
}
