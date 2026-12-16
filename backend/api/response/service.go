package response

type ServiceCreate struct {
	Errors []FieldError `json:"errors"`
}

type ServiceUpdate struct {
	Errors []FieldError `json:"errors"`
	Linked *LinkList    `json:"linked"`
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

type ServiceDelete struct {
	Linked *LinkList `json:"linked"`
}
