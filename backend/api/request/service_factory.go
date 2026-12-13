package request

func NewServiceCreate() *ServiceCreate {
	return &ServiceCreate{}
}

func NewServiceUpdate() *ServiceUpdate {
	return &ServiceUpdate{}
}

func NewServiceDelete() *ServiceDelete {
	return &ServiceDelete{}
}

func NewServiceMigrate() *ServiceMigrate {
	return &ServiceMigrate{}
}

func NewServiceContainers() *ServiceContainers {
	return &ServiceContainers{}
}

func NewServiceComposeUp() *ServiceComposeUp {
	return &ServiceComposeUp{}
}

func NewServiceComposeDown() *ServiceComposeDown {
	return &ServiceComposeDown{}
}
