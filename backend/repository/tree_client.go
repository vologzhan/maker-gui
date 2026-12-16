package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
)

// clients — записанные клиенты сервиса по имени.
func (b *treeBuilder) clients(s *models.Service) ([]*ClientNode, error) {
	clients, err := s.Clients()
	if err != nil {
		return nil, err
	}
	out := make([]*ClientNode, 0, len(clients))
	for _, c := range clients {
		node, err := b.client(c)
		if err != nil {
			return nil, err
		}
		out = append(out, node)
	}
	sortByName(out, func(n *ClientNode) string { return n.Values.Name })

	return out, nil
}

// clientDrafts дописывает незаписанных клиентов сервиса.
func (b *treeBuilder) clientDrafts(node *ServiceNode) error {
	for _, d := range b.r.clientDrafts.children(node.Id) {
		if b.r.clients[d.Id] != nil {
			continue
		}
		client := &ClientNode{Node: draftNode(d)}
		if err := client.check(b.r.ClientErrors(node.Id, d.Id, d.Values)); err != nil {
			return err
		}
		node.Clients = append(node.Clients, client)
		if d.Values.Source == "" {
			if err := b.manualContent(client); err != nil {
				return err
			}
			continue
		}
		// источник не найден — ошибка source_id у узла
		source, err := b.r.newClientSource(node.Id, d.Values.Source)
		if _, err := fieldErrorsOf(err); err != nil {
			return err
		}
		if source != nil {
			client.Source = source.Id()
		}
	}

	return nil
}

// manualContent — методы и файлы Dto ручного клиента, записанные и черновики: те же узлы, что у API
// сервиса. Путь метода уже полный.
func (b *treeBuilder) manualContent(node *ClientNode) error {
	var err error
	if node.Endpoints, err = b.endpoints(node.Id, func(path string) string { return path }); err != nil {
		return err
	}
	if node.Requests, err = b.files(node.Id, models.SectionRequest); err != nil {
		return err
	}
	node.Responses, err = b.files(node.Id, models.SectionResponse)

	return err
}

// client — записанный клиент: у клиента к сервису методы, Dto и поля — в порядке кода. Значения, которых maker не разобрал, —
// ошибки узлов.
func (b *treeBuilder) client(c *models.Client) (*ClientNode, error) {
	values, valuesErr := c.Values()
	node := &ClientNode{Node: effective(&b.r.clientDrafts, c.Id(), values)}
	errs, err := fieldErrors(valuesErr)
	if err != nil {
		return nil, err
	}
	if node.Draft {
		if errs, err = b.r.ClientErrors(c.Service().Id(), c.Id(), node.Values); err != nil {
			return nil, err
		}
	}
	node.addErrors(errs)
	if c.Manual() {
		return node, b.manualContent(node)
	}
	sources := node.linkSource(c)

	if node.Endpoints, err = b.clientEndpoints(c, sources); err != nil {
		return nil, err
	}
	if node.Requests, err = clientFiles(c, models.SectionRequest, sources); err != nil {
		return nil, err
	}
	node.Responses, err = clientFiles(c, models.SectionResponse, sources)

	return node, err
}

// linkSource находит источник клиента c и расхождения с ним; ответ — id узла клиента → id узла источника.
// Источник, который не читается, — ошибка клиента: дерево остаётся.
func (n *ClientNode) linkSource(c *models.Client) map[uuid.UUID]uuid.UUID {
	source, err := clientSource(c)
	if err == nil && source == nil {
		n.Stale = []models.Stale{{Kind: models.KindService, Change: models.StaleRemoved, Text: c.Source()}}
		return nil
	}
	var src models.SourceApi
	var st models.ClientState
	if err == nil {
		src, st, err = linkedClient(c, source)
	}
	if err != nil {
		n.addErrors(models.FieldErrors{{Message: err.Error()}})
		return nil
	}
	n.Source, n.Stale = source.Id(), models.ClientStale(src, st)

	out := map[uuid.UUID]uuid.UUID{}
	for _, m := range st.Methods {
		out[m.Id] = m.Source
	}
	for _, d := range st.Dtos {
		out[d.Id] = d.Source
		for _, f := range d.Fields {
			out[f.Id] = f.Source
		}
	}

	return out
}

// clientEndpoints — методы клиента к сервису; у черновика метода свои только таймаут и повторы.
func (b *treeBuilder) clientEndpoints(c *models.Client, sources map[uuid.UUID]uuid.UUID) ([]*EndpointNode, error) {
	endpoints, err := c.Endpoints()
	if err != nil {
		return nil, err
	}
	out := make([]*EndpointNode, 0, len(endpoints))
	for _, e := range endpoints {
		values, valuesErr := e.Values()
		node := &EndpointNode{Node: effective(&b.r.endpointDrafts, e.Id(), values), FullPath: e.FullPath()}
		node.Source = sources[e.Id()]
		if node.Draft {
			values.TimeoutMs, values.Retries = node.Values.TimeoutMs, node.Values.Retries
			node.Values = values
			node.addErrors(values.CallErrors())
		}
		if err := node.check(fieldErrors(valuesErr)); err != nil {
			return nil, err
		}
		out = append(out, node)
	}

	return out, nil
}

// clientFiles — единственный файл раздела клиента к сервису с Dto.
func clientFiles(c *models.Client, section models.Section, sources map[uuid.UUID]uuid.UUID) ([]*DtoFileNode, error) {
	files, err := c.DtoFiles(section)
	if err != nil {
		return nil, err
	}

	out := make([]*DtoFileNode, 0, len(files))
	for _, f := range files {
		file := &DtoFileNode{Node: diskNode(f.Id(), models.DtoFileValues{Section: section, Name: f.Name()}), Dtos: []*DtoNode{}}
		dtos, err := f.Dtos()
		if err != nil {
			return nil, err
		}
		for _, d := range dtos {
			dto, err := clientDto(d, sources)
			if err != nil {
				return nil, err
			}
			file.Dtos = append(file.Dtos, dto)
		}
		out = append(out, file)
	}

	return out, nil
}

func clientDto(d *models.Dto, sources map[uuid.UUID]uuid.UUID) (*DtoNode, error) {
	fields, err := d.Fields()
	if err != nil {
		return nil, err
	}

	node := &DtoNode{Node: diskNode(d.Id(), models.DtoValues{Name: d.Name()}), Fields: []*FieldNode{}}
	node.Source = sources[d.Id()]
	for _, f := range fields {
		values, typeErr := f.Values()
		field := diskNode(f.Id(), values)
		field.Source = sources[f.Id()]
		if typeErr != nil {
			field.Errors = typeError(field.Errors, typeErr)
		}
		node.Fields = append(node.Fields, &field)
	}

	return node, nil
}
