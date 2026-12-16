package response

import "github.com/google/uuid"

type TreeGet struct {
	Templates   []string      `json:"templates"`
	Services    []TreeService `json:"services"`
	FieldTypes  []string      `json:"field_types"`
	ColumnTypes []string      `json:"column_types"`
}

type TreeService struct {
	Id            uuid.UUID        `json:"id"`
	Name          string           `json:"name"`
	SavedName     string           `json:"saved_name"`
	Template      string           `json:"template"`
	HasEntities   bool             `json:"has_entities"`
	HasApi        bool             `json:"has_api"`
	Fixed         bool             `json:"fixed"`
	Entities      []TreeEntity     `json:"entities"`
	Controllers   []TreeController `json:"controllers"`
	Migration     *TreeMigration   `json:"migration"`
	HasMigrations bool             `json:"has_migrations"`
	HasDocker     bool             `json:"has_docker"`
	Draft         bool             `json:"draft"`
	Errors        []FieldError     `json:"errors"`
	Requests      []TreeDtoFile    `json:"requests"`
	Responses     []TreeDtoFile    `json:"responses"`
	HasClients    bool             `json:"has_clients"`
	Clients       []TreeClient     `json:"clients"`
}

type TreeEntity struct {
	Id          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	SavedName   string          `json:"saved_name"`
	Attributes  []TreeAttribute `json:"attributes"`
	M2m         bool            `json:"m2m"`
	LinkColumns []uuid.UUID     `json:"link_columns"`
	LinkTables  []string        `json:"link_tables"`
	Relations   []TreeRelation  `json:"relations"`
	Draft       bool            `json:"draft"`
	Errors      []FieldError    `json:"errors"`
}

type TreeAttribute struct {
	Id         uuid.UUID    `json:"id"`
	NameDb     string       `json:"name_db"`
	SavedName  string       `json:"saved_name"`
	SavedType  string       `json:"saved_type"`
	Default    string       `json:"default"`
	FkTable    string       `json:"fk_table"`
	FkColumn   string       `json:"fk_column"`
	FkType     string       `json:"fk_type"`
	Nullable   bool         `json:"nullable"`
	PrimaryKey bool         `json:"primary_key"`
	Draft      bool         `json:"draft"`
	Type       string       `json:"type"`
	Length     int          `json:"length"`
	Unique     bool         `json:"unique"`
	Link       bool         `json:"link"`
	PkRow      bool         `json:"pk_row"`
	Errors     []FieldError `json:"errors"`
	EkService  string       `json:"ek_service"`
	EkTable    string       `json:"ek_table"`
	EkColumn   string       `json:"ek_column"`
	EkType     string       `json:"ek_type"`
}

type TreeController struct {
	Id        uuid.UUID      `json:"id"`
	Name      string         `json:"name"`
	SavedName string         `json:"saved_name"`
	Path      string         `json:"path"`
	Endpoints []TreeEndpoint `json:"endpoints"`
	Draft     bool           `json:"draft"`
	Errors    []FieldError   `json:"errors"`
}

type TreeEndpoint struct {
	Id         uuid.UUID    `json:"id"`
	Name       string       `json:"name"`
	SavedName  string       `json:"saved_name"`
	Method     string       `json:"method"`
	Path       string       `json:"path"`
	FullPath   string       `json:"full_path"`
	Draft      bool         `json:"draft"`
	RequestId  *uuid.UUID   `json:"request_id"`
	ResponseId *uuid.UUID   `json:"response_id"`
	Errors     []FieldError `json:"errors"`
	SourceId   *uuid.UUID   `json:"source_id"`
	TimeoutMs  *int         `json:"timeout_ms"`
	Retries    *int         `json:"retries"`
}

type TreeDto struct {
	Id        uuid.UUID    `json:"id"`
	Name      string       `json:"name"`
	SavedName string       `json:"saved_name"`
	Fields    []TreeField  `json:"fields"`
	Draft     bool         `json:"draft"`
	Errors    []FieldError `json:"errors"`
	SourceId  *uuid.UUID   `json:"source_id"`
}

type TreeField struct {
	Id         uuid.UUID    `json:"id"`
	Name       string       `json:"name"`
	SavedName  string       `json:"saved_name"`
	Type       string       `json:"type"`
	Array      bool         `json:"array"`
	Optional   bool         `json:"optional"`
	Header     string       `json:"header"`
	Draft      bool         `json:"draft"`
	Errors     []FieldError `json:"errors"`
	FromPath   bool         `json:"from_path"`
	FromHeader bool         `json:"from_header"`
	FromBody   bool         `json:"from_body"`
	FromQuery  bool         `json:"from_query"`
	DtoId      *uuid.UUID   `json:"dto_id"`
	SourceId   *uuid.UUID   `json:"source_id"`
}

type TreeMigration struct {
	Name string `json:"name"`
	Up   string `json:"up"`
	Down string `json:"down"`
}

type TreeRelation struct {
	Id          uuid.UUID    `json:"id"`
	Name        string       `json:"name"`
	Kind        string       `json:"kind"`
	Table       string       `json:"table"`
	JoinFrom    string       `json:"join_from"`
	JoinTo      string       `json:"join_to"`
	Placeholder string       `json:"placeholder"`
	Warn        string       `json:"warn"`
	Errors      []FieldError `json:"errors"`
}

type TreeDtoFile struct {
	Id        uuid.UUID    `json:"id"`
	Name      string       `json:"name"`
	SavedName string       `json:"saved_name"`
	Dtos      []TreeDto    `json:"dtos"`
	Draft     bool         `json:"draft"`
	Errors    []FieldError `json:"errors"`
}

type TreeStale struct {
	Kind   string `json:"kind"`
	Change string `json:"change"`
	Text   string `json:"text"`
}

type TreeClient struct {
	Id        uuid.UUID      `json:"id"`
	Name      string         `json:"name"`
	SavedName string         `json:"saved_name"`
	Source    string         `json:"source"`
	SourceId  *uuid.UUID     `json:"source_id"`
	Url       string         `json:"url"`
	TimeoutMs int            `json:"timeout_ms"`
	Retries   int            `json:"retries"`
	Endpoints []TreeEndpoint `json:"endpoints"`
	Requests  []TreeDtoFile  `json:"requests"`
	Responses []TreeDtoFile  `json:"responses"`
	Stale     []TreeStale    `json:"stale"`
	Draft     bool           `json:"draft"`
	Errors    []FieldError   `json:"errors"`
}
