package adapters_test

import (
	"bytes"
	"encoding/csv"
	"kpo2/internal/adapters"
	"kpo2/internal/container"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConsolePersistenceAndExport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "course.json")
	export := filepath.Join(dir, "result.csv")
	config := container.Config{DataPath: path, Policy: "zero"}
	c, err := container.New(config)
	if err != nil {
		t.Fatal(err)
	}
	input := "student;s1;Иван Иванов\ncriterion;hw;ДЗ;10;2\ncriterion;exam;Экзамен;20;3\ngrade;s1;hw;5\ngrade;s1;exam;20\ngrade;s1;exam;21\ntotal;s1\nexport;" + export + "\nexit\n"
	var out bytes.Buffer
	if err = c.Console(strings.NewReader(input), &out).Run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Итог: 80.00%") || !strings.Contains(out.String(), "Ошибка:") {
		t.Fatal(out.String())
	}
	second, err := container.New(config)
	if err != nil {
		t.Fatal(err)
	}
	total, err := second.Service.Total("s1")
	if err != nil || total != 80 {
		t.Fatalf("reload: %g %v", total, err)
	}
	data, err := os.ReadFile(export)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[1][1] != "Иван Иванов" || rows[1][2] != "80.00" {
		t.Fatalf("%v", rows)
	}
	if err = second.Service.Export(path); err == nil {
		t.Fatal("overwrote database")
	}
	if err = second.Service.Cancel("s1", "exam"); err != nil {
		t.Fatal(err)
	}
	total, err = second.Service.Total("s1")
	if err != nil || total != 20 {
		t.Fatalf("cancel: %g %v", total, err)
	}
}
func TestCorruptStorageIsNotOverwritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "course.json")
	data := []byte(`{"version":1,"students":[{"id":"s","name":"S"}],"criteria":[{"id":"c","name":"C","max_score":10,"weight":1}],"evaluations":[{"student_id":"s","criterion_id":"c","score":12}]}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	r := &adapters.JSONRepository{Path: path}
	if _, err := r.Load(); err == nil {
		t.Fatal("invalid file accepted")
	}
	c, err := container.New(container.Config{DataPath: path, Policy: "zero"})
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Service.AddStudent("other", "Other"); err == nil {
		t.Fatal("mutation accepted")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, after) {
		t.Fatal("corrupt file overwritten")
	}
}
