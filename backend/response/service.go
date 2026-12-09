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

type ServiceComposeDown struct {
}

// dto
type ServiceContainer struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Ports  string `json:"ports"`
}
