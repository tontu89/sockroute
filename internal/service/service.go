// sockroute/internal/service/service.go
package service

import (
	"github.com/kardianos/service"
)

type Program struct {
	RunFunc  func()
	StopFunc func()
}

func (p *Program) Start(s service.Service) error {
	go p.RunFunc()
	return nil
}

func (p *Program) Stop(s service.Service) error {
	if p.StopFunc != nil {
		p.StopFunc()
	}
	return nil
}

func New(name, displayName, description string, prog *Program) (service.Service, error) {
	svcConfig := &service.Config{
		Name:        name,
		DisplayName: displayName,
		Description: description,
	}
	return service.New(prog, svcConfig)
}
