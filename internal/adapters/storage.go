package adapters

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"kpo2/internal/application"
	"kpo2/internal/domain"
	"os"
	"path/filepath"
	"strconv"
)

type studentDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type criterionDTO struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Maximum float64 `json:"max_score"`
	Weight  float64 `json:"weight"`
}
type evaluationDTO struct {
	Student   string  `json:"student_id"`
	Criterion string  `json:"criterion_id"`
	Score     float64 `json:"score"`
	Comment   string  `json:"comment"`
}
type courseDTO struct {
	Version     int             `json:"version"`
	Students    []studentDTO    `json:"students"`
	Criteria    []criterionDTO  `json:"criteria"`
	Evaluations []evaluationDTO `json:"evaluations"`
}
type JSONRepository struct{ Path string }

var _ application.Repository = (*JSONRepository)(nil)

func (r *JSONRepository) Load() (*domain.Course, error) {
	data, err := os.ReadFile(r.Path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.NewCourse(), nil
	}
	if err != nil {
		return nil, err
	}
	var dto courseDTO
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&dto); err != nil {
		return nil, fmt.Errorf("повреждён файл данных: %w", err)
	}
	var extra any
	if err = decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("лишние данные после JSON")
	}
	if dto.Version != 1 {
		return nil, fmt.Errorf("неподдерживаемая версия данных: %d", dto.Version)
	}
	c := domain.NewCourse()
	for _, s := range dto.Students {
		if err = c.AddStudent(domain.ID(s.ID), s.Name); err != nil {
			return nil, err
		}
	}
	for _, r := range dto.Criteria {
		if err = c.AddCriterion(domain.ID(r.ID), r.Name, r.Maximum, r.Weight); err != nil {
			return nil, err
		}
	}
	seen := make(map[[2]string]bool)
	for _, e := range dto.Evaluations {
		key := [2]string{e.Student, e.Criterion}
		if seen[key] {
			return nil, fmt.Errorf("повторная оценка в файле")
		}
		seen[key] = true
		if err = c.Evaluate(domain.ID(e.Student), domain.ID(e.Criterion), e.Score, e.Comment); err != nil {
			return nil, err
		}
	}
	return c, nil
}
func (r *JSONRepository) Save(c *domain.Course) error {
	dto := courseDTO{Version: 1, Students: []studentDTO{}, Criteria: []criterionDTO{}, Evaluations: []evaluationDTO{}}
	for _, s := range c.Students() {
		dto.Students = append(dto.Students, studentDTO{string(s.ID()), s.Name()})
		grades, err := c.Evaluations(s.ID())
		if err != nil {
			return err
		}
		for _, e := range grades {
			dto.Evaluations = append(dto.Evaluations, evaluationDTO{string(e.StudentID()), string(e.CriterionID()), e.Score().Value(), e.Comment()})
		}
	}
	for _, r := range c.Criteria() {
		dto.Criteria = append(dto.Criteria, criterionDTO{string(r.ID()), r.Name(), r.Maximum(), r.Weight()})
	}
	data, err := json.MarshalIndent(dto, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(r.Path, append(data, '\n'))
}
func atomicWrite(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".pos-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

type CSVExporter struct{ DataPath string }

var _ application.Exporter = CSVExporter{}

func (e CSVExporter) Export(path string, results []application.Result) error {
	a, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	b, err := filepath.Abs(e.DataPath)
	if err != nil {
		return err
	}
	if a == b {
		return fmt.Errorf("экспорт не может перезаписывать файл данных")
	}
	if source, err := os.Stat(e.DataPath); err == nil {
		if target, err := os.Stat(path); err == nil && os.SameFile(source, target) {
			return fmt.Errorf("экспорт не может перезаписывать файл данных")
		}
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err = w.Write([]string{"student_id", "name", "total_percent"}); err != nil {
		return err
	}
	for _, r := range results {
		if err = w.Write([]string{r.StudentID, r.Name, strconv.FormatFloat(r.Total, 'f', 2, 64)}); err != nil {
			return err
		}
	}
	w.Flush()
	if err = w.Error(); err != nil {
		return err
	}
	return atomicWrite(path, buf.Bytes())
}
