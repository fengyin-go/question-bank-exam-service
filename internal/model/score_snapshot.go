package model

type ScoreSnapshot struct{ Values []int }

// Clone returns an independent deep copy. Snapshots capture scores at a point in
// time, so the result must not share its backing array with the receiver — a
// later mutation of either side must not backflow into the other.
func (s *ScoreSnapshot) Clone() *ScoreSnapshot {
	if s == nil {
		return nil
	}
	dup := make([]int, len(s.Values))
	copy(dup, s.Values)
	return &ScoreSnapshot{Values: dup}
}
