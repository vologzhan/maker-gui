package models

import "github.com/google/uuid"

// dtoSpace — место, где имена Dto уникальны, а поля и endpoint ссылаются на Dto: API сервиса или
// один клиент. nameFree — правило занятых имён раздела.
type dtoSpace struct {
	listFiles     func(Section) ([]*DtoFile, error)
	listEndpoints func() ([]*Endpoint, error)
	nameFree      func(section Section, name string, others []string) error
}

// ApiArea — область API, владелец методов и Dto: сервис или его ручной клиент.
type ApiArea interface {
	Id() uuid.UUID
	// Service — сам сервис или сервис клиента: запись — его Flush
	Service() *Service
	DtoFiles(Section) ([]*DtoFile, error)
	Dtos(Section) ([]*Dto, error)
	DtoRefs(Section) ([]DtoRef, error)
	DtoEndpoints(*Dto) ([]*Endpoint, error)
	FactoryMethods(Section) (map[uuid.UUID][]string, error)
}

var (
	_ ApiArea = (*Service)(nil)
	_ ApiArea = (*Client)(nil)
)

func (s *Service) Service() *Service { return s }

// FactoryMethods — у Dto клиента фабрик нет.
func (c *Client) FactoryMethods(Section) (map[uuid.UUID][]string, error) { return nil, nil }

// Area — сервис или клиент, которому принадлежит файл.
func (f *DtoFile) Area() ApiArea {
	if f.client != nil {
		return f.client
	}

	return f.service
}
