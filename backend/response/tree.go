package response

import "github.com/google/uuid"

type TreeGet struct {
	Templates   []string      `json:"templates"`
	Services    []TreeService `json:"services"`
	FieldTypes  []string      `json:"field_types"`
	ColumnTypes []string      `json:"column_types"`
}

// dto
type TreeService struct {
	Id             uuid.UUID        `json:"id"`
	Name           string           `json:"name"`
	SavedName      string           `json:"saved_name"`
	Template       string           `json:"template"`
	HasEntities    bool             `json:"has_entities"`
	HasControllers bool             `json:"has_controllers"`
	HasFields      bool             `json:"has_fields"`
	Fixed          bool             `json:"fixed"`
	Entities       []TreeEntity     `json:"entities"`
	Controllers    []TreeController `json:"controllers"`
	Migration      *TreeMigration   `json:"migration"`
	HasMigrations  bool             `json:"has_migrations"`
	HasDocker      bool             `json:"has_docker"`
	Draft          bool             `json:"draft"`
	Errors         []TreeFieldError `json:"errors"`
}

// dto
type TreeEntity struct {
	Id          uuid.UUID        `json:"id"`
	Name        string           `json:"name"`
	SavedName   string           `json:"saved_name"`
	Attributes  []TreeAttribute  `json:"attributes"`
	M2m         bool             `json:"m2m"`
	LinkColumns []uuid.UUID      `json:"link_columns"`
	LinkTables  []string         `json:"link_tables"`
	Relations   []TreeRelation   `json:"relations"`
	Draft       bool             `json:"draft"`
	Errors      []TreeFieldError `json:"errors"`
}

// dto
type TreeAttribute struct {
	Id         uuid.UUID        `json:"id"`
	NameDb     string           `json:"name_db"`
	SavedName  string           `json:"saved_name"`
	SavedType  string           `json:"saved_type"`
	Default    string           `json:"default"`
	FkTable    string           `json:"fk_table"`
	FkColumn   string           `json:"fk_column"`
	FkType     string           `json:"fk_type"`
	Nullable   bool             `json:"nullable"`
	PrimaryKey bool             `json:"primary_key"`
	Draft      bool             `json:"draft"`
	Type       string           `json:"type"`
	Length     int              `json:"length"`
	Unique     bool             `json:"unique"`
	Link       bool             `json:"link"`
	PkRow      bool             `json:"pk_row"`
	Errors     []TreeFieldError `json:"errors"`
}

// dto
type TreeController struct {
	Id        uuid.UUID        `json:"id"`
	Name      string           `json:"name"`
	SavedName string           `json:"saved_name"`
	Path      string           `json:"path"`
	Endpoints []TreeEndpoint   `json:"endpoints"`
	Dtos      []TreeDto        `json:"dtos"`
	Draft     bool             `json:"draft"`
	Errors    []TreeFieldError `json:"errors"`
}

// dto
type TreeEndpoint struct {
	Id        uuid.UUID        `json:"id"`
	Name      string           `json:"name"`
	SavedName string           `json:"saved_name"`
	Method    string           `json:"method"`
	Path      string           `json:"path"`
	FullPath  string           `json:"full_path"`
	Draft     bool             `json:"draft"`
	Request   []TreeField      `json:"request"`
	Response  []TreeField      `json:"response"`
	Errors    []TreeFieldError `json:"errors"`
}

// dto
type TreeDto struct {
	Id        uuid.UUID        `json:"id"`
	Name      string           `json:"name"`
	SavedName string           `json:"saved_name"`
	Fields    []TreeField      `json:"fields"`
	Draft     bool             `json:"draft"`
	Errors    []TreeFieldError `json:"errors"`
}

// dto
type TreeField struct {
	Id        uuid.UUID        `json:"id"`
	Name      string           `json:"name"`
	SavedName string           `json:"saved_name"`
	Type      string           `json:"type"`
	Array     bool             `json:"array"`
	Optional  bool             `json:"optional"`
	Source    string           `json:"source"`
	Draft     bool             `json:"draft"`
	Errors    []TreeFieldError `json:"errors"`
}

// dto
type TreeMigration struct {
	Name string `json:"name"`
	Up   string `json:"up"`
	Down string `json:"down"`
}

// dto
type TreeRelation struct {
	Id          uuid.UUID        `json:"id"`
	Name        string           `json:"name"`
	Kind        string           `json:"kind"`
	Table       string           `json:"table"`
	JoinFrom    string           `json:"join_from"`
	JoinTo      string           `json:"join_to"`
	Placeholder string           `json:"placeholder"`
	Warn        string           `json:"warn"`
	Errors      []TreeFieldError `json:"errors"`
}

// dto
type TreeFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
