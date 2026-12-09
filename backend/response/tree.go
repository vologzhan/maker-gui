package response

import "github.com/google/uuid"

type TreeGet struct {
	Templates []string      `json:"templates"`
	Services  []TreeService `json:"services"`
}

// dto
type TreeService struct {
	Id             uuid.UUID        `json:"id"`
	Name           string           `json:"name"`
	Template       string           `json:"template"`
	HasEntities    bool             `json:"has_entities"`
	HasControllers bool             `json:"has_controllers"`
	HasFields      bool             `json:"has_fields"`
	RoutePaths     bool             `json:"route_paths"`
	SharedTypes    bool             `json:"shared_types"`
	Fixed          bool             `json:"fixed"`
	Entities       []TreeEntity     `json:"entities"`
	Controllers    []TreeController `json:"controllers"`
}

// dto
type TreeEntity struct {
	Id         uuid.UUID       `json:"id"`
	Name       string          `json:"name"`
	Attributes []TreeAttribute `json:"attributes"`
}

// dto
type TreeAttribute struct {
	Id         uuid.UUID `json:"id"`
	NameDb     string    `json:"name_db"`
	TypeDb     string    `json:"type_db"`
	Default    string    `json:"default"`
	FkTable    string    `json:"fk_table"`
	FkType     string    `json:"fk_type"`
	Nullable   bool      `json:"nullable"`
	PrimaryKey bool      `json:"primary_key"`
	Draft      bool      `json:"draft"`
	Missing    []string  `json:"missing"`
}

// dto
type TreeController struct {
	Id        uuid.UUID      `json:"id"`
	Name      string         `json:"name"`
	Path      string         `json:"path"`
	Endpoints []TreeEndpoint `json:"endpoints"`
	Dtos      []TreeDto      `json:"dtos"`
}

// dto
type TreeEndpoint struct {
	Id       uuid.UUID   `json:"id"`
	Name     string      `json:"name"`
	Method   string      `json:"method"`
	Path     string      `json:"path"`
	FullPath string      `json:"full_path"`
	Draft    bool        `json:"draft"`
	Missing  []string    `json:"missing"`
	Request  []TreeField `json:"request"`
	Response []TreeField `json:"response"`
}

// dto
type TreeDto struct {
	Id     uuid.UUID   `json:"id"`
	Name   string      `json:"name"`
	Fields []TreeField `json:"fields"`
}

// dto
type TreeField struct {
	Id       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Array    bool      `json:"array"`
	Optional bool      `json:"optional"`
	Source   string    `json:"source"`
	Draft    bool      `json:"draft"`
	Missing  []string  `json:"missing"`
	Error    string    `json:"error"`
}
