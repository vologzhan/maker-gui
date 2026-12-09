package response

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/models"
)

type ServiceList struct {
	Items []Service `json:"items"`
}

type Service struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	// Template — набор шаблонов, по которому прочитан сервис
	Template    string `json:"template"`
	Entities    bool   `json:"entities"`
	Controllers bool   `json:"controllers"`
	// RoutePaths — пути endpoint задаются отдельно от имён
	RoutePaths bool `json:"route_paths"`
	// SharedTypes — имена endpoint должны быть уникальны во всём сервисе
	SharedTypes bool `json:"shared_types"`
	ReadOnly    bool `json:"read_only"`
}

func NewServiceList(services []*models.Service) *ServiceList {
	items := make([]Service, len(services))
	for i, service := range services {
		items[i] = newService(service)
	}

	return &ServiceList{items}
}

func newService(service *models.Service) Service {
	return Service{
		service.Id(),
		strcase.ToKebab(service.Name()),
		service.Root().Name(),
		service.HasEntities(),
		service.HasControllers(),
		service.HasRoutePaths(),
		service.SharedTypes(),
		service.ReadOnly(),
	}
}
