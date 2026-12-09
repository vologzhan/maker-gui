package main

import (
	"embed"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-gui/backend/controller"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker/template"
)

//go:embed frontend/dist/*
var frontendFs embed.FS

//go:embed all:templates/*
var templateFs embed.FS

const (
	templateDirGo    = "templates/go"
	templateDirMaker = "templates/maker"
)

func main() {
	server := newServer()

	err := newBackend(server)
	if err != nil {
		log.Fatal(err)
	}

	newFrontend(server)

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

	goSet, err := newTemplateSet("go", templateDirGo, srcDir)
	if err != nil {
		return err
	}
	goSet.SharedTypes = true

	sets := []models.TemplateSet{goSet}

	// сам maker-gui: его контроллеры читаются по шаблонам templates/maker
	selfDir, ok := getSelfDir()
	if ok {
		makerSet, err := newTemplateSet("maker", templateDirMaker, filepath.Dir(selfDir))
		if err != nil {
			return err
		}
		makerSet.Only = filepath.Base(selfDir)
		makerSet.ReadOnly = os.Getenv("MAKER_SELF_EDIT") == ""

		sets = append(sets, makerSet)
	} else {
		log.Printf("maker-gui sources not found: set MAKER_GUI_DIR to view them")
	}

	controller.New(server, sets...)

	return nil
}

func newTemplateSet(name, templateDir, srcDir string) (models.TemplateSet, error) {
	tpl, err := template.New(templateFs, templateDir)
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
// если в ней есть backend/controller.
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

	if info, err := os.Stat(filepath.Join(dir, "backend", "controller")); err != nil || !info.IsDir() {
		return "", false
	}

	return dir, true
}

func newFrontend(server *echo.Echo) {
	subFS := echo.MustSubFS(frontendFs, "frontend/dist")
	fileServer := echo.WrapHandler(http.FileServer(http.FS(subFS)))

	server.GET("/*", func(ctx echo.Context) error {
		return fileServer(ctx)
	})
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
