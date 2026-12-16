package request

func NewClientCreate() *ClientCreate {
	return &ClientCreate{}
}

func NewClientItem() *ClientItem {
	return &ClientItem{}
}

func NewClientUpdate() *ClientUpdate {
	return &ClientUpdate{}
}

func NewClientSelection() *ClientSelection {
	return &ClientSelection{}
}

func NewClientRefresh() *ClientRefresh {
	return &ClientRefresh{}
}

func NewClientDelete() *ClientDelete {
	return &ClientDelete{}
}
