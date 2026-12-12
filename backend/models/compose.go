package models

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	composeFile = "docker-compose.yaml"
	// composeUpTimeout — `up -d` может скачивать образы (FAQ 12)
	composeUpTimeout = 5 * time.Minute
	composePsTimeout = 30 * time.Second
	// composePsFormat — строка на контейнер: имя, статус («Up 5 seconds», «Exited (1) …» — с кодом выхода, FAQ 16.1), порты
	composePsFormat = "{{.Name}}\t{{.Status}}\t{{.Ports}}"
)

// Container — контейнер из `docker compose ps`.
type Container struct {
	Name   string
	Status string
	Ports  string
}

// Функции ниже работают с папкой сервиса на диске и не трогают дерево:
// их вызывают после http.Unlock.

// HasCompose — есть ли docker-compose.yaml в папке сервиса.
func HasCompose(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, composeFile))
	return err == nil && !info.IsDir()
}

// ComposeContainers — все контейнеры сервиса, и остановленные тоже (`docker compose ps --all`, FAQ 16). Ошибка — 422 с выводом.
func ComposeContainers(ctx context.Context, dir string) ([]Container, error) {
	out, err := compose(ctx, dir, composePsTimeout, "ps", "--all", "--format", composePsFormat)
	if err != nil {
		return nil, err
	}
	return ParseComposePs(out), nil
}

// ComposeUp — `docker compose up -d --wait` в папке сервиса: ответ приходит, когда контейнеры
// запущены и прошли healthcheck. Нет docker-compose.yaml или ошибка — 422.
func ComposeUp(ctx context.Context, dir string) error {
	if !HasCompose(dir) {
		return unprocessable("в папке сервиса нет %s", composeFile)
	}
	_, err := compose(ctx, dir, composeUpTimeout, "up", "-d", "--wait")
	return err
}

// ComposeDown — `docker compose down` в папке сервиса, без -v: volumes сохраняются (FAQ 7).
// Нет docker-compose.yaml или ошибка — 422.
func ComposeDown(ctx context.Context, dir string) error {
	if !HasCompose(dir) {
		return unprocessable("в папке сервиса нет %s", composeFile)
	}
	_, err := compose(ctx, dir, composeUpTimeout, "down")
	return err
}

// WithCompose выполняет run при запущенном docker сервиса. Уже запущен — только run;
// не запущен — `up -d --wait` перед run и `down` после, даже если run упал.
// Нет docker-compose.yaml — только run.
func WithCompose(ctx context.Context, dir string, run func() error) error {
	if !HasCompose(dir) {
		return run()
	}
	running, err := composeRunning(ctx, dir)
	if err != nil {
		return err
	}
	if running {
		return run()
	}

	if err := ComposeUp(ctx, dir); err != nil {
		_ = ComposeDown(context.WithoutCancel(ctx), dir)
		return err
	}
	err = run()
	if downErr := ComposeDown(context.WithoutCancel(ctx), dir); err == nil {
		err = downErr
	}
	return err
}

// composeRunning — запущен ли хотя бы один контейнер сервиса (статус «Up …»).
func composeRunning(ctx context.Context, dir string) (bool, error) {
	out, err := compose(ctx, dir, composePsTimeout, "ps", "--format", composePsFormat)
	if err != nil {
		return false, err
	}
	for _, c := range ParseComposePs(out) {
		if strings.HasPrefix(c.Status, "Up") {
			return true, nil
		}
	}
	return false, nil
}

// ParseComposePs разбирает вывод `docker compose ps --format composePsFormat`.
func ParseComposePs(out string) []Container {
	containers := []Container{}
	for line := range strings.Lines(out) {
		line = strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		parts = append(parts, "", "")
		containers = append(containers, Container{Name: parts[0], Status: parts[1], Ports: parts[2]})
	}
	return containers
}

// compose запускает `docker compose args...` в dir и возвращает stdout: предупреждения
// docker в stderr не должны попасть в разбор. Ошибка — 422 с выводом команды (stderr, затем stdout).
func compose(ctx context.Context, dir string, timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "docker", append([]string{"compose"}, args...)...)
	cmd.Dir = dir
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String() + "\n" + stdout.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", unprocessable("%s", msg)
	}
	return stdout.String(), nil
}
