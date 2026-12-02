package adapters

import (
	"bufio"
	"fmt"
	"io"
	"kpo2/internal/application"
	"strconv"
	"strings"
)

type Console struct {
	Service *application.Service
	In      io.Reader
	Out     io.Writer
}

const help = `Команды (разделитель — ;):
student;ID;ФИО                     — добавить студента
students                           — список студентов
criterion;ID;Название;Максимум;Вес  — добавить критерий
criteria                           — рубрикатор
grade;Студент;Критерий;Балл;Комментарий — выставить/исправить оценку
cancel;Студент;Критерий             — отменить оценку
grades;Студент                      — оценки студента
total;Студент                       — итог в процентах
export;Путь.csv                     — экспорт итогов всех студентов
help                               — помощь
exit                               — выход
Дробные числа вводятся с точкой. Символ ; внутри полей не поддерживается.`

func (c *Console) Run() error {
	fmt.Fprintln(c.Out, "ПОС — Преподавательская оценка студентов")
	fmt.Fprintln(c.Out, help)
	scanner := bufio.NewScanner(c.In)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for {
		fmt.Fprint(c.Out, "> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "exit" {
			return nil
		}
		if err := c.Execute(line); err != nil {
			fmt.Fprintln(c.Out, "Ошибка:", err)
		}
	}
	return scanner.Err()
}
func (c *Console) Execute(line string) error {
	p := strings.Split(line, ";")
	for i := range p {
		p[i] = strings.TrimSpace(p[i])
	}
	need := func(n int) error {
		if len(p) != n {
			return fmt.Errorf("команда %s: нужно %d полей после имени команды; см. help", p[0], n-1)
		}
		return nil
	}
	var err error
	switch p[0] {
	case "help":
		if err = need(1); err != nil {
			return err
		}
		fmt.Fprintln(c.Out, help)
		return nil
	case "student":
		if err = need(3); err != nil {
			return err
		}
		err = c.Service.AddStudent(p[1], p[2])
	case "criterion":
		if err = need(5); err != nil {
			return err
		}
		max, e := strconv.ParseFloat(p[3], 64)
		if e != nil {
			return fmt.Errorf("некорректный максимум")
		}
		weight, e := strconv.ParseFloat(p[4], 64)
		if e != nil {
			return fmt.Errorf("некорректный вес")
		}
		err = c.Service.AddCriterion(p[1], p[2], max, weight)
	case "grade":
		if len(p) == 4 {
			p = append(p, "")
		}
		if err = need(5); err != nil {
			return err
		}
		score, e := strconv.ParseFloat(p[3], 64)
		if e != nil {
			return fmt.Errorf("некорректный балл")
		}
		err = c.Service.Evaluate(p[1], p[2], score, p[4])
	case "cancel":
		if err = need(3); err != nil {
			return err
		}
		err = c.Service.Cancel(p[1], p[2])
	case "students":
		if err = need(1); err != nil {
			return err
		}
		items, e := c.Service.Students()
		if e != nil {
			return e
		}
		for _, s := range items {
			fmt.Fprintf(c.Out, "%s | %s\n", s.ID(), s.Name())
		}
		if len(items) == 0 {
			fmt.Fprintln(c.Out, "Студентов нет")
		}
		return nil
	case "criteria":
		if err = need(1); err != nil {
			return err
		}
		items, e := c.Service.Criteria()
		if e != nil {
			return e
		}
		for _, r := range items {
			fmt.Fprintf(c.Out, "%s | %s | максимум %g | вес %g\n", r.ID(), r.Name(), r.Maximum(), r.Weight())
		}
		if len(items) == 0 {
			fmt.Fprintln(c.Out, "Рубрикатор пуст")
		}
		return nil
	case "grades":
		if err = need(2); err != nil {
			return err
		}
		items, e := c.Service.Evaluations(p[1])
		if e != nil {
			return e
		}
		for _, g := range items {
			fmt.Fprintf(c.Out, "%s | %g | %s\n", g.CriterionID(), g.Score().Value(), g.Comment())
		}
		if len(items) == 0 {
			fmt.Fprintln(c.Out, "Оценок нет")
		}
		return nil
	case "total":
		if err = need(2); err != nil {
			return err
		}
		value, e := c.Service.Total(p[1])
		if e != nil {
			return e
		}
		fmt.Fprintf(c.Out, "Итог: %.2f%%\n", value)
		return nil
	case "export":
		if err = need(2); err != nil {
			return err
		}
		if p[1] == "" {
			return fmt.Errorf("укажите путь CSV")
		}
		err = c.Service.Export(p[1])
	default:
		return fmt.Errorf("неизвестная команда; введите help")
	}
	if err == nil {
		fmt.Fprintln(c.Out, "Готово")
	}
	return err
}
