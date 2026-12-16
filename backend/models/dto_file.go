package models

import (
	"regexp"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
)

// Section — раздел Dto сервиса: Request и Response устроены одинаково. Значение — namespace
// шаблона, папка в api/ и имя пакета.
type Section string

const (
	SectionRequest  Section = "request"
	SectionResponse Section = "response"
)

// Sections — оба раздела в порядке дерева.
var Sections = []Section{SectionRequest, SectionResponse}

const dtoFileName = "name"

// camelFile — имя файла Dto на диске (№3); остальные файлы папки (x_test.go) — рукописные (Р7).
var camelFile = regexp.MustCompile(`^[a-z][a-zA-Z0-9]*$`)

// DtoFile — файл с Dto одного раздела (группа). Имя — без расширения, рядом лежит <имя>_factory.go.
type DtoFile struct {
	id      uuid.UUID
	node    *maker.Node
	service *Service
	client  *Client // nil — файл API сервиса
	space   *dtoSpace
	section Section
	dtos    []*Dto
}

func (f *DtoFile) Id() uuid.UUID     { return f.id }
func (f *DtoFile) Section() Section  { return f.section }
func (f *DtoFile) Service() *Service { return f.service }

// Client — клиент, которому принадлежит файл; nil — файл API сервиса.
func (f *DtoFile) Client() *Client { return f.client }

// Name — имя файла; у клиента — имя раздела: request или response.
func (f *DtoFile) Name() string {
	if f.client != nil {
		return string(f.section)
	}

	return SnakeName(f.node.ValueString(dtoFileName))
}

// dtoNamespace — namespace Dto в шаблоне: у клиента оба раздела лежат в одном узле.
func (f *DtoFile) dtoNamespace() string {
	if f.client != nil {
		return string(f.section)
	}

	return "dto"
}

// checkNotClient — у клиента ровно по одному файлу на раздел.
func (f *DtoFile) checkNotClient() error {
	if f.client != nil {
		return badRequest("file '%s' of client '%s' cannot be renamed or deleted", f.Name(), f.client.Name())
	}

	return nil
}

// DtoFiles — файлы Dto раздела; пусто, если у сервиса нет API.
func (s *Service) DtoFiles(section Section) ([]*DtoFile, error) {
	if !s.hasApi {
		return []*DtoFile{}, nil
	}

	if s.files[section] == nil {
		nodes, err := s.node.Children(string(section))
		if err != nil {
			return nil, err
		}

		files := make([]*DtoFile, 0, len(nodes))
		for _, node := range nodes {
			if name := node.ValueString(dtoFileName); camelFile.MatchString(name) && name != tsIndexFile {
				files = append(files, s.newDtoFile(node, section))
			}
		}
		s.files[section] = files
	}

	return s.files[section], nil
}

// FindDtoFile — файл раздела с именем name; nil — такого нет.
func (s *Service) FindDtoFile(section Section, name string) (*DtoFile, error) {
	files, err := s.DtoFiles(section)
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		if f.Name() == SnakeName(name) {
			return f, nil
		}
	}

	return nil, nil
}

// Dtos — Dto файла в порядке кода.
func (f *DtoFile) Dtos() ([]*Dto, error) {
	if f.dtos == nil {
		nodes, err := f.node.Children(f.dtoNamespace())
		if err != nil {
			return nil, err
		}

		f.dtos = make([]*Dto, 0, len(nodes))
		for _, node := range nodes {
			f.dtos = append(f.dtos, &Dto{node: node, file: f})
		}
	}

	return f.dtos, nil
}

// Rename переименовывает файл вместе с файлом фабрик.
func (f *DtoFile) Rename(name string) error {
	if err := f.checkNotClient(); err != nil {
		return err
	}
	name = SnakeName(name)
	if err := f.service.checkDtoFileName(f.section, name, f); err != nil {
		return err
	}

	return f.node.SetValues(map[string]string{dtoFileName: name})
}

// Delete удаляет файл со всеми его Dto. Ссылки на них из других файлов выбирает список
// удаления, здесь их не трогаем.
func (f *DtoFile) Delete() error {
	if err := f.checkNotClient(); err != nil {
		return err
	}
	if err := f.node.Delete(); err != nil {
		return err
	}

	f.service.files[f.section] = slices.Delete(f.service.files[f.section], f)

	return nil
}

func (s *Service) newDtoFile(node *maker.Node, section Section) *DtoFile {
	return &DtoFile{id: node.Id(), node: node, service: s, space: &s.dtoSpace, section: section}
}

// NewDtoFile создаёт файл Dto: пишется и без Dto (№24).
func NewDtoFile(s *Service, section Section, id uuid.UUID, name string) (*DtoFile, error) {
	if err := s.CheckApi(); err != nil {
		return nil, err
	}
	name = SnakeName(name)
	if err := s.checkDtoFileName(section, name, nil); err != nil {
		return nil, err
	}

	node, err := s.node.CreateChild(string(section), id, map[string]string{dtoFileName: name})
	if err != nil {
		return nil, err
	}

	file := s.newDtoFile(node, section)
	file.dtos = []*Dto{}
	s.files[section] = append(s.files[section], file)

	return file, nil
}

// checkDtoFileName — имя файла допустимо и не занято другим файлом раздела.
func (s *Service) checkDtoFileName(section Section, name string, self *DtoFile) error {
	if errs := (DtoFileValues{Name: name}).Validate(); len(errs) > 0 {
		return errs
	}

	files, err := s.DtoFiles(section)
	if err != nil {
		return err
	}
	for _, f := range files {
		if f != self && f.Name() == name {
			return NameTaken("name", "file '%s' already exists in %s", name, section)
		}
	}

	return nil
}
