package request

type TemplateTree struct {
	// Set — набор шаблонов; пусто — основной
	Set string `query:"set"`
}
