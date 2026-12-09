package response

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/models"
)

type ControllerList struct {
	Items []Controller `json:"items"`
}

type Controller struct {
	Id        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	Path      string     `json:"path"`
	Endpoints []Endpoint `json:"endpoints"`
}

type Endpoint struct {
	Id     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Method string    `json:"method"`
	// Path — путь относительно контроллера
	Path string `json:"path"`
	// FullPath — адрес, по которому endpoint доступен
	FullPath string `json:"full_path"`
}

func NewControllerList(controllers []*models.Controller) *ControllerList {
	items := make([]Controller, len(controllers))
	for i, c := range controllers {
		items[i] = newController(c)
	}

	return &ControllerList{items}
}

func newController(c *models.Controller) Controller {
	endpoints := make([]Endpoint, 0, len(c.MustEndpoints()))
	for _, e := range c.MustEndpoints() {
		endpoints = append(endpoints, Endpoint{
			e.Id(),
			strcase.ToSnake(e.Name()),
			e.Method(),
			e.Path(),
			e.FullPath(),
		})
	}

	return Controller{c.Id(), strcase.ToSnake(c.Name()), c.Path(), endpoints}
}
