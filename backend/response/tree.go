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
	Template       string           `json:"template"`
	HasEntities    bool             `json:"has_entities"`
	HasControllers bool             `json:"has_controllers"`
	HasFields      bool             `json:"has_fields"`
	Fixed          bool             `json:"fixed"`
	Entities       []TreeEntity     `json:"entities"`
	Controllers    []TreeController `json:"controllers"`
	DefaultName    bool             `json:"default_name"`
	Migration      *TreeMigration   `json:"migration"`
	HasMigrations  bool             `json:"has_migrations"`
}

// dto
type TreeEntity struct {
	Id          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	Attributes  []TreeAttribute `json:"attributes"`
	DefaultName bool            `json:"default_name"`
	M2m         bool            `json:"m2m"`
	Relations   []TreeRelation  `json:"relations"`
}

// dto
type TreeAttribute struct {
	Id          uuid.UUID `json:"id"`
	NameDb      string    `json:"name_db"`
	Default     string    `json:"default"`
	FkTable     string    `json:"fk_table"`
	FkColumn    string    `json:"fk_column"`
	FkType      string    `json:"fk_type"`
	Nullable    bool      `json:"nullable"`
	PrimaryKey  bool      `json:"primary_key"`
	Draft       bool      `json:"draft"`
	Missing     []string  `json:"missing"`
	Type        string    `json:"type"`
	Length      int       `json:"length"`
	Error       string    `json:"error"`
	DefaultName bool      `json:"default_name"`
	Unique      bool      `json:"unique"`
	Link        bool      `json:"link"`
	PkRow       bool      `json:"pk_row"`
}

// dto
type TreeController struct {
	Id          uuid.UUID      `json:"id"`
	Name        string         `json:"name"`
	Path        string         `json:"path"`
	Endpoints   []TreeEndpoint `json:"endpoints"`
	Dtos        []TreeDto      `json:"dtos"`
	DefaultName bool           `json:"default_name"`
}

// dto
type TreeEndpoint struct {
	Id          uuid.UUID   `json:"id"`
	Name        string      `json:"name"`
	Method      string      `json:"method"`
	Path        string      `json:"path"`
	FullPath    string      `json:"full_path"`
	Draft       bool        `json:"draft"`
	Missing     []string    `json:"missing"`
	Request     []TreeField `json:"request"`
	Response    []TreeField `json:"response"`
	DefaultName bool        `json:"default_name"`
}

// dto
type TreeDto struct {
	Id          uuid.UUID   `json:"id"`
	Name        string      `json:"name"`
	Fields      []TreeField `json:"fields"`
	DefaultName bool        `json:"default_name"`
}

// dto
type TreeField struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Array       bool      `json:"array"`
	Optional    bool      `json:"optional"`
	Source      string    `json:"source"`
	Draft       bool      `json:"draft"`
	Missing     []string  `json:"missing"`
	Error       string    `json:"error"`
	DefaultName bool      `json:"default_name"`
}

// dto
type TreeMigration struct {
	Name string `json:"name"`
	Up   string `json:"up"`
	Down string `json:"down"`
}

// dto
type TreeRelation struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Kind        string    `json:"kind"`
	Table       string    `json:"table"`
	Via         string    `json:"via"`
	Placeholder string    `json:"placeholder"`
	// Warn — причина предупреждения у условного автоимени: numbered, self, suffix, collision; пусто — нет
	Warn    string   `json:"warn"`
	Missing []string `json:"missing"`
}
