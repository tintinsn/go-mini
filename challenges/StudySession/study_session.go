package main

type StudySession struct {
	Skill       string
	MinuesSpent int
	Correct     float64
	Total       float64
}

func (s StudySession) Accuracy() float64 {
	if s.Total != 0 && s.Correct <= s.Total {
		return (s.Correct / s.Total) * 100
	}
	return 0
}
