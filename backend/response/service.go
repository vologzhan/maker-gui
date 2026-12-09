package response

type ServiceCreate struct {
}

type ServiceUpdate struct {
}

type ServiceDelete struct {
}

type ServiceReload struct {
}

type ServiceMigrate struct {
}

type ServiceContainers struct {
	HasCompose bool               `json:"has_compose"`
	Containers []ServiceContainer `json:"containers"`
}

type ServiceComposeUp struct {
}

// dto
type ServiceContainer struct {
	Name  string `json:"name"`
	State string `json:"state"`
	Ports string `json:"ports"`
}
