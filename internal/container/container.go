
package container

import (
	"fmt"
	"io"
	"kpo2/internal/adapters"
	"kpo2/internal/application"
	"kpo2/internal/domain"
)

type Config struct {
	DataPath string
	Policy   string
}


type Container struct {
	Repository application.Repository
	Exporter   application.Exporter
	Strategy   domain.TotalStrategy
	Totals     *domain.TotalService
	Service    *application.Service
}

func New(config Config) (*Container, error) {
	if config.DataPath == "" {
		return nil, fmt.Errorf("путь данных обязателен")
	}
	var strategy domain.TotalStrategy
	switch config.Policy {
	case "zero":
		strategy = domain.MissingAsZero{}
	case "strict":
		strategy = domain.RequireComplete{}
	default:
		return nil, fmt.Errorf("policy должна быть zero или strict")
	}
	c := &Container{Repository: &adapters.JSONRepository{Path: config.DataPath}, Exporter: adapters.CSVExporter{DataPath: config.DataPath}, Strategy: strategy}
	c.Totals = domain.NewTotalService(c.Strategy)
	c.Service = application.NewService(c.Repository, c.Totals, c.Exporter)
	return c, nil
}
func (c *Container) Console(in io.Reader, out io.Writer) *adapters.Console {
	return &adapters.Console{Service: c.Service, In: in, Out: out}
}
