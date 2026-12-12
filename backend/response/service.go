package response

type ServiceCreate struct {
	Errors []ServiceFieldError `json:"errors"`
}

type ServiceUpdate struct {
	Errors []ServiceFieldError `json:"errors"`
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

// dto
type ServiceFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
