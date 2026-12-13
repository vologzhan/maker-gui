package response

type ServiceCreate struct {
	Errors []FieldError `json:"errors"`
}

type ServiceUpdate struct {
	Errors []FieldError `json:"errors"`
}

type ServiceContainers struct {
	HasCompose bool               `json:"has_compose"`
	Containers []ServiceContainer `json:"containers"`
}

type ServiceContainer struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Ports  string `json:"ports"`
}
