package models

import (
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker/template"
)

// TemplateSet — набор шаблонов и дерево исходников, прочитанное по нему.
type TemplateSet struct {
	Name     string
	Template *template.Namespace
	Node     *maker.Node
	// Only — имя единственного сервиса набора; пусто — все сервисы в папке исходников
	Only string
	// SrcDir — папка исходников, нужна, чтобы перечитать их
	SrcDir string
}

type Root struct {
	set      TemplateSet
	services []*Service
	// onBeforeReload вызывается перед заменой дерева: прежние модели ещё действительны
	onBeforeReload func()
	// onReload вызывается после того, как исходники перечитаны
	onReload func()
}

func (r *Root) Name() string                  { return r.set.Name }
func (r *Root) Template() *template.Namespace { return r.set.Template }

func (r *Root) Services() ([]*Service, error) {
	if r.services == nil {
		nodes, err := r.set.Node.Children("service")
		if err != nil {
			return nil, err
		}

		r.services = make([]*Service, 0, len(nodes))

		for _, node := range nodes {
			name := node.ValueString(serviceName)
			if r.set.Only != "" && strcase.ToKebab(name) != strcase.ToKebab(r.set.Only) {
				continue
			}

			_ = newService(node, r, r.onDisk(name, "controller"), r.onDisk(name, clientNamespace))
		}
	}

	return r.services, nil
}

// ServiceNamed — записанный сервис набора с именем name; nil — такого нет.
func (r *Root) ServiceNamed(name string) (*Service, error) {
	services, err := r.Services()
	if err != nil {
		return nil, err
	}
	for _, s := range services {
		if s.Name() == name {
			return s, nil
		}
	}

	return nil, nil
}

// Reload перечитывает исходники: прежние модели набора больше не действительны.
func (r *Root) Reload() error {
	node, err := maker.New(r.set.Template, r.set.SrcDir)
	if err != nil {
		return err
	}

	if r.onBeforeReload != nil {
		r.onBeforeReload()
	}

	r.set.Node = node
	r.services = nil

	if r.onReload != nil {
		r.onReload()
	}

	return nil
}

// OnReload задаёт функцию, вызываемую после того, как исходники перечитаны.
func (r *Root) OnReload(f func()) { r.onReload = f }

// OnBeforeReload задаёт функцию, вызываемую, когда исходники прочитаны заново,
// но прежние модели ещё не заменены.
func (r *Root) OnBeforeReload(f func()) { r.onBeforeReload = f }

func NewRoot(set TemplateSet) *Root {
	return &Root{set: set}
}

// Fixed — набор с одним фиксированным сервисом (Only): его нельзя создать, удалить, переименовать.
func (r *Root) Fixed() bool { return r.set.Only != "" }

// CheckNotFixed — в фиксированном наборе сервис нельзя создать или изменить (403).
func (r *Root) CheckNotFixed() error {
	if r.Fixed() {
		return forbidden("template set '%s' has a fixed service", r.Name())
	}
	return nil
}

// checkServiceNameFree — имя сервиса не занято другим сервисом набора (сравнение в kebab) или посторонней
// папкой, которая появилась на диске после чтения.
func (r *Root) checkServiceNameFree(name string, self *Service) error {
	services, err := r.Services()
	if err != nil {
		return err
	}

	for _, s := range services {
		if s != self && strcase.ToKebab(s.Name()) == strcase.ToKebab(name) {
			return NameTaken("name", "service '%s' already exists", name)
		}
	}
	folder := strcase.ToKebab(name)
	if self != nil && strcase.ToKebab(self.Name()) == folder {
		return nil
	}

	return checkNoFolder(r.set.SrcDir, folder)
}

// forgetService убирает сервис из списка набора.
func (r *Root) forgetService(s *Service) {
	r.services = slices.Delete(r.services, s)
}
