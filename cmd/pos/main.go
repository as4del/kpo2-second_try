package main

import (
	"flag"
	"fmt"
	"kpo2/internal/container"
	"os"
)

func main() {
	data := flag.String("data", "data/course.json", "путь файла данных")
	policy := flag.String("policy", "zero", "пропущенные оценки: zero или strict")
	flag.Parse()
	c, err := container.New(container.Config{DataPath: *data, Policy: *policy})
	if err == nil {
		err = c.Console(os.Stdin, os.Stdout).Run()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
}
