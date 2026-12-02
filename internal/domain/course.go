
package domain

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type ID string

func validID(id ID) bool    { return strings.TrimSpace(string(id)) != "" }
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }


type Score struct{ value float64 }

func NewScore(value, maximum float64) (Score, error) {
	if !finite(maximum) || maximum <= 0 || !finite(value) || value < 0 || value > maximum {
		return Score{}, fmt.Errorf("балл должен быть конечным числом от 0 до %g", maximum)
	}
	return Score{value}, nil
}
func (s Score) Value() float64 { return s.value }

type Student struct {
	id   ID
	name string
}

func (s Student) ID() ID       { return s.id }
func (s Student) Name() string { return s.name }

type Criterion struct {
	id              ID
	name            string
	maximum, weight float64
}

func (c Criterion) ID() ID           { return c.id }
func (c Criterion) Name() string     { return c.name }
func (c Criterion) Maximum() float64 { return c.maximum }
func (c Criterion) Weight() float64  { return c.weight }

type Evaluation struct {
	studentID, criterionID ID
	score                  Score
	comment                string
}

func (e Evaluation) StudentID() ID   { return e.studentID }
func (e Evaluation) CriterionID() ID { return e.criterionID }
func (e Evaluation) Score() Score    { return e.score }
func (e Evaluation) Comment() string { return e.comment }


type Course struct {
	students    map[ID]Student
	criteria    map[ID]Criterion
	evaluations map[ID]map[ID]Evaluation
}

func NewCourse() *Course {
	return &Course{make(map[ID]Student), make(map[ID]Criterion), make(map[ID]map[ID]Evaluation)}
}
func (c *Course) AddStudent(id ID, name string) error {
	name = strings.TrimSpace(name)
	if !validID(id) || name == "" {
		return fmt.Errorf("ID и имя студента обязательны")
	}
	if _, ok := c.students[id]; ok {
		return fmt.Errorf("студент %q уже существует", id)
	}
	c.students[id] = Student{id, name}
	return nil
}
func (c *Course) AddCriterion(id ID, name string, maximum, weight float64) error {
	name = strings.TrimSpace(name)
	if !validID(id) || name == "" {
		return fmt.Errorf("ID и название критерия обязательны")
	}
	if !finite(maximum) || maximum <= 0 || !finite(weight) || weight <= 0 {
		return fmt.Errorf("максимум и вес должны быть конечными положительными числами")
	}
	if _, ok := c.criteria[id]; ok {
		return fmt.Errorf("критерий %q уже существует", id)
	}
	c.criteria[id] = Criterion{id, name, maximum, weight}
	return nil
}
func (c *Course) HasStudent(id ID) bool { _, ok := c.students[id]; return ok }
func (c *Course) Students() []Student {
	out := make([]Student, 0, len(c.students))
	for _, s := range c.students {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
	return out
}
func (c *Course) Criteria() []Criterion {
	out := make([]Criterion, 0, len(c.criteria))
	for _, r := range c.criteria {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
	return out
}
func (c *Course) Evaluations(student ID) ([]Evaluation, error) {
	if !c.HasStudent(student) {
		return nil, fmt.Errorf("студент %q не найден", student)
	}
	out := make([]Evaluation, 0, len(c.evaluations[student]))
	for _, e := range c.evaluations[student] {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].criterionID < out[j].criterionID })
	return out, nil
}


type EvaluationFactory struct{}

func (EvaluationFactory) Create(c *Course, student, criterion ID, value float64, comment string) (Evaluation, error) {
	if !c.HasStudent(student) {
		return Evaluation{}, fmt.Errorf("студент %q не найден", student)
	}
	r, ok := c.criteria[criterion]
	if !ok {
		return Evaluation{}, fmt.Errorf("критерий %q отсутствует в рубрикаторе", criterion)
	}
	score, err := NewScore(value, r.maximum)
	if err != nil {
		return Evaluation{}, err
	}
	return Evaluation{student, criterion, score, strings.TrimSpace(comment)}, nil
}


func (c *Course) Evaluate(student, criterion ID, value float64, comment string) error {
	e, err := (EvaluationFactory{}).Create(c, student, criterion, value, comment)
	if err != nil {
		return err
	}
	if c.evaluations[student] == nil {
		c.evaluations[student] = make(map[ID]Evaluation)
	}
	c.evaluations[student][criterion] = e
	return nil
}
func (c *Course) Cancel(student, criterion ID) error {
	if !c.HasStudent(student) {
		return fmt.Errorf("студент %q не найден", student)
	}
	if _, ok := c.evaluations[student][criterion]; !ok {
		return fmt.Errorf("оценка не найдена")
	}
	delete(c.evaluations[student], criterion)
	return nil
}
