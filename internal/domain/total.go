package domain

import (
	"fmt"
	"math"
)


type TotalStrategy interface {
	Calculate(criteria []Criterion, grades []Evaluation) (float64, error)
}
type MissingAsZero struct{}
type RequireComplete struct{}

func (MissingAsZero) Calculate(c []Criterion, e []Evaluation) (float64, error) {
	return weighted(c, e, false)
}
func (RequireComplete) Calculate(c []Criterion, e []Evaluation) (float64, error) {
	return weighted(c, e, true)
}
func weighted(criteria []Criterion, grades []Evaluation, strict bool) (float64, error) {
	if len(criteria) == 0 {
		return 0, fmt.Errorf("рубрикатор пуст")
	}
	byID := make(map[ID]float64, len(grades))
	for _, e := range grades {
		byID[e.criterionID] = e.score.value
	}
	maxWeight := 0.0
	for _, r := range criteria {
		maxWeight = math.Max(maxWeight, r.weight)
	}
	numerator, denominator := 0.0, 0.0
	for _, r := range criteria {
		value, ok := byID[r.id]
		if strict && !ok {
			return 0, fmt.Errorf("не выставлена оценка по критерию %q", r.id)
		}
		w := r.weight / maxWeight
		numerator += (value / r.maximum) * w
		denominator += w
	}
	return math.Min(100, 100*(numerator/denominator)), nil
}

type TotalService struct{ strategy TotalStrategy }

func NewTotalService(strategy TotalStrategy) *TotalService { return &TotalService{strategy} }
func (s *TotalService) Calculate(c *Course, student ID) (float64, error) {
	grades, err := c.Evaluations(student)
	if err != nil {
		return 0, err
	}
	return s.strategy.Calculate(c.Criteria(), grades)
}
