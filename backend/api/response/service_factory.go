package response

import "github.com/vologzhan/maker-gui/models"

func NewServiceCreate(errs models.FieldErrors) *ServiceCreate {
	return &ServiceCreate{Errors: FieldErrors(errs)}
}

func NewServiceUpdate(errs models.FieldErrors, list *models.LinkList) *ServiceUpdate {
	return &ServiceUpdate{Errors: FieldErrors(errs), Linked: NewLinkList(list)}
}

func NewServiceContainers(hasCompose bool, containers []models.Container) *ServiceContainers {
	res := &ServiceContainers{HasCompose: hasCompose, Containers: make([]ServiceContainer, 0, len(containers))}
	for _, ct := range containers {
		res.Containers = append(res.Containers, *NewServiceContainer(ct))
	}

	return res
}

func NewServiceContainer(ct models.Container) *ServiceContainer {
	return &ServiceContainer{Name: ct.Name, Status: ct.Status, Ports: ct.Ports}
}

func NewServiceDelete(list *models.LinkList) *ServiceDelete {
	return &ServiceDelete{Linked: NewLinkList(list)}
}
