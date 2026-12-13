package main

import (
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-gui/api/controller"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
	"github.com/vologzhan/maker/template"
)

const (
	templateDirGo    = "go"
	templateDirMaker = "maker"
)

func main() {
	server := newServer()

	err := newBackend(server)
	if err != nil {
		log.Fatal(err)
	}

	err = newFrontend(server)
	if err != nil {
		log.Fatal(err)
	}

	port := "1551"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	err = server.Start(":" + port)
	if err != nil {
		log.Fatal(err)
	}
}

func newBackend(server *echo.Echo) error {
	srcDir, err := getSourceDir()
	if err != nil {
		return err
	}

	tplFs, err := templatesFS()
	if err != nil {
		return err
	}

	goSet, err := newTemplateSet(tplFs, "go", templateDirGo, srcDir)
	if err != nil {
		return err
	}

	sets := []models.TemplateSet{goSet}

	// сам maker-gui: его контроллеры читаются по шаблонам templates/maker
	selfDir, ok := getSelfDir()
	if ok {
		makerSet, err := newTemplateSet(tplFs, "maker", templateDirMaker, filepath.Dir(selfDir))
		if err != nil {
			return err
		}
		makerSet.Only = filepath.Base(selfDir)

		sets = append(sets, makerSet)
	} else {
		log.Printf("maker-gui sources not found: set MAKER_GUI_DIR to view them")
	}

	controller.New(server, repository.New(sets...))

	return nil
}

func newTemplateSet(tplFs fs.FS, name, templateDir, srcDir string) (models.TemplateSet, error) {
	tpl, err := template.New(tplFs, templateDir)
	if err != nil {
		return models.TemplateSet{}, err
	}

	mak, err := maker.New(tpl, srcDir)
	if err != nil {
		return models.TemplateSet{}, err
	}

	return models.TemplateSet{Name: name, Template: tpl, Node: mak, SrcDir: srcDir}, nil
}

// getSelfDir — папка исходников maker-gui: MAKER_GUI_DIR или папка по умолчанию,
// если в ней есть backend/api/controller.
func getSelfDir() (string, bool) {
	dir := os.Getenv("MAKER_GUI_DIR")
	if dir == "" {
		var err error
		if dir, err = defaultSelfDir(); err != nil {
			return "", false
		}
	}

	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}

	if info, err := os.Stat(filepath.Join(dir, "backend", "api", "controller")); err != nil || !info.IsDir() {
		return "", false
	}

	return dir, true
}

func newFrontend(server *echo.Echo) error {
	frontFs, err := frontendFS()
	if err != nil {
		return err
	}
	fileServer := echo.WrapHandler(http.FileServer(http.FS(frontFs)))

	server.GET("/*", func(ctx echo.Context) error {
		return fileServer(ctx)
	})

	return nil
}

func newServer() *echo.Echo {
	server := echo.New()
	server.Use(middleware.RequestLogger())
	server.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
		AllowMethods: []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete},
	}))

	return server
}
