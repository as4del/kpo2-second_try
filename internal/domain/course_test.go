package domain

import (
	"math"
	"testing"
)

func fixture(t *testing.T) *Course {
	t.Helper()
	c := NewCourse()
	for _, err := range []error{c.AddStudent("s1", "Иван"), c.AddCriterion("hw", "Домашнее задание", 10, 2), c.AddCriterion("exam", "Экзамен", 20, 3)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	return c
}
func TestEvaluationInvariants(t *testing.T) {
	cases := []struct {
		name               string
		student, criterion ID
		score              float64
	}{
		{"negative", "s1", "hw", -1}, {"above maximum", "s1", "hw", 11}, {"unknown student", "x", "hw", 1}, {"unknown criterion", "s1", "x", 1}, {"NaN", "s1", "hw", math.NaN()}, {"infinity", "s1", "hw", math.Inf(1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := fixture(t)
			if err := c.Evaluate(tc.student, tc.criterion, tc.score, ""); err == nil {
				t.Fatal("expected rejection")
			}
			grades, _ := c.Evaluations("s1")
			if len(grades) != 0 {
				t.Fatal("invalid grade was stored")
			}
		})
	}
	for _, score := range []float64{0, 10} {
		c := fixture(t)
		if err := c.Evaluate("s1", "hw", score, ""); err != nil {
			t.Fatal(err)
		}
	}
}
func TestCorrectionCancellationAndTotals(t *testing.T) {
	c := fixture(t)
	zero := NewTotalService(MissingAsZero{})
	strict := NewTotalService(RequireComplete{})
	if err := c.Evaluate("s1", "hw", 5, ""); err != nil {
		t.Fatal(err)
	}
	total, err := zero.Calculate(c, "s1")
	if err != nil || math.Abs(total-20) > 1e-9 {
		t.Fatalf("got %g, %v", total, err)
	}
	if _, err = strict.Calculate(c, "s1"); err == nil {
		t.Fatal("incomplete grades accepted")
	}
	if err = c.Evaluate("s1", "exam", 20, ""); err != nil {
		t.Fatal(err)
	}
	total, err = strict.Calculate(c, "s1")
	if err != nil || math.Abs(total-80) > 1e-9 {
		t.Fatalf("got %g, %v", total, err)
	}
	if err = c.Evaluate("s1", "hw", 10, "исправлено"); err != nil {
		t.Fatal(err)
	}
	if err = c.Evaluate("s1", "hw", 12, ""); err == nil {
		t.Fatal("invalid replacement accepted")
	}
	total, _ = zero.Calculate(c, "s1")
	if total != 100 {
		t.Fatalf("got %g", total)
	}
	if err = c.Cancel("s1", "hw"); err != nil {
		t.Fatal(err)
	}
	total, _ = zero.Calculate(c, "s1")
	if math.Abs(total-60) > 1e-9 {
		t.Fatalf("got %g", total)
	}
	if err = c.Cancel("s1", "hw"); err == nil {
		t.Fatal("missing grade cancelled")
	}
}
func TestRubricInvariants(t *testing.T) {
	for _, pair := range [][2]float64{{0, 1}, {-1, 1}, {1, 0}, {1, -1}, {math.NaN(), 1}, {1, math.Inf(1)}} {
		c := NewCourse()
		if err := c.AddCriterion("x", "X", pair[0], pair[1]); err == nil {
			t.Fatalf("accepted %v", pair)
		}
	}
	c := fixture(t)
	if err := c.AddStudent("s1", "Другой"); err == nil {
		t.Fatal("duplicate student")
	}
	if err := c.AddCriterion("hw", "Другое", 1, 1); err == nil {
		t.Fatal("duplicate criterion")
	}
	students := c.Students()
	students[0] = Student{}
	if !c.HasStudent("s1") {
		t.Fatal("external mutation")
	}
	empty := NewCourse()
	_ = empty.AddStudent("s", "S")
	if _, err := NewTotalService(MissingAsZero{}).Calculate(empty, "s"); err == nil {
		t.Fatal("empty rubric accepted")
	}
}
