package main

type StudySession struct {
	Skill string
	MinuesSpent int
	Correct float64
	Total float64
}

func (s StudySession) Accuracy() float64 {
	return (s.Correct / s.Total) * 100
}

