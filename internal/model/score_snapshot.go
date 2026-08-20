package model

type ScoreSnapshot struct{ Values []int }

func (s *ScoreSnapshot) Clone() *ScoreSnapshot { return s }
