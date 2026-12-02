package application

import "kpo2/internal/domain"


type Repository interface {
	Load() (*domain.Course, error)
	Save(*domain.Course) error
}
type Result struct {
	StudentID string
	Name      string
	Total     float64
}
type Exporter interface {
	Export(path string, results []Result) error
}

type Service struct {
	repository Repository
	totals     *domain.TotalService
	exporter   Exporter
}

func NewService(r Repository, t *domain.TotalService, e Exporter) *Service { return &Service{r, t, e} }
func (s *Service) change(f func(*domain.Course) error) error {
	c, err := s.repository.Load()
	if err != nil {
		return err
	}
	if err = f(c); err != nil {
		return err
	}
	return s.repository.Save(c)
}
func (s *Service) AddStudent(id, name string) error {
	return s.change(func(c *domain.Course) error { return c.AddStudent(domain.ID(id), name) })
}
func (s *Service) AddCriterion(id, name string, max, weight float64) error {
	return s.change(func(c *domain.Course) error { return c.AddCriterion(domain.ID(id), name, max, weight) })
}
func (s *Service) Evaluate(student, criterion string, score float64, comment string) error {
	return s.change(func(c *domain.Course) error {
		return c.Evaluate(domain.ID(student), domain.ID(criterion), score, comment)
	})
}
func (s *Service) Cancel(student, criterion string) error {
	return s.change(func(c *domain.Course) error { return c.Cancel(domain.ID(student), domain.ID(criterion)) })
}
func (s *Service) Students() ([]domain.Student, error) {
	c, e := s.repository.Load()
	if e != nil {
		return nil, e
	}
	return c.Students(), nil
}
func (s *Service) Criteria() ([]domain.Criterion, error) {
	c, e := s.repository.Load()
	if e != nil {
		return nil, e
	}
	return c.Criteria(), nil
}
func (s *Service) Evaluations(id string) ([]domain.Evaluation, error) {
	c, e := s.repository.Load()
	if e != nil {
		return nil, e
	}
	return c.Evaluations(domain.ID(id))
}
func (s *Service) Total(id string) (float64, error) {
	c, e := s.repository.Load()
	if e != nil {
		return 0, e
	}
	return s.totals.Calculate(c, domain.ID(id))
}
func (s *Service) Export(path string) error {
	c, err := s.repository.Load()
	if err != nil {
		return err
	}
	results := make([]Result, 0)
	for _, student := range c.Students() {
		total, err := s.totals.Calculate(c, student.ID())
		if err != nil {
			return err
		}
		results = append(results, Result{string(student.ID()), student.Name(), total})
	}
	return s.exporter.Export(path, results)
}
