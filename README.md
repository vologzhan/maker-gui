# Build and run

## 1. Customize template(s)

Use the existing [go template](./templates/go), or use it as an example and replace it with your own template.
Read about the [template syntax](https://github.com/vologzhan/maker)

## 2. Build `maker_app` binary file

`frontend/dist` is not stored in git: build the frontend first, then the binary (it embeds `frontend/dist`).

```sh
make npm-install
make build-front
make build
```

## 3. Move `maker_app` to the directory with your projects

Projects are searched in the executable path (in the directory containing the `maker_app` file)

## 4. Run and use

Run the binary:
```sh
./maker_app
```

Open in a browser: http://localhost:1551

The port can be changed with the `PORT` environment variable: `PORT=8080 ./maker_app`

### Template sets

- `templates/go` — services in the projects folder (`<name>-service`).
- `templates/maker` — maker-gui itself: its `backend/controller`, `backend/request`, `backend/response`
  and the API client in `frontend/src/api` are shown in the UI as the `maker-gui` service.
  This service can't be created, renamed or deleted. The sources are looked up in `MAKER_GUI_DIR`
  (by default the current folder in dev mode and `maker-gui` next to the binary otherwise).

maker-gui refuses to overwrite a file that was changed on disk after it had been read: the change is not
written and the sources are reloaded. After editing code in an editor press «↻ Перечитать».

# Run dev

Projects will be searched in path `../`

Clone this repository to directory with your projects and run the backend (port 1551):

```sh
make run-dev
```

and the frontend dev server (Vite, proxies `/api` to the backend) in another terminal:

```sh
make npm-install   # once
make run-front
```

Environment variables for an isolated dev run (all optional, defaults are used when unset):

- `MAKER_SRC_DIR` — folder with projects for `make run-dev` (default `../`);
- `PORT` — backend port (default `1551`);
- `VITE_PORT` — frontend dev server port (default `5173`);
- `MAKER_BACKEND_URL` — backend address that Vite proxies `/api` to (default `http://localhost:1551`).

For example, a test copy of the projects on other ports:

```sh
MAKER_SRC_DIR=/tmp/maker-test PORT=1552 make run-dev
VITE_PORT=5174 MAKER_BACKEND_URL=http://localhost:1552 make run-front
```

Frontend checks: `npm run check` and `npm test` in `frontend/`. The built frontend (`frontend/dist`) is not
committed: only `frontend/dist/.gitkeep` is kept so that the backend compiles without a build.

## Changing maker-gui's own API

Controllers, endpoints and DTO of maker-gui are created with maker itself (through the running maker-gui:
the UI or its API), not by hand. maker writes the Go handler stub, `backend/request|response/<controller>.go`,
the route in `backend/controller/<controller>/di.go` and the TypeScript client
`frontend/src/api/{controller,request,response}/<controller>.ts`. Only handler bodies and the format
checks in `backend/request/validate.go` are written by hand. Restart `make run-dev` to pick up new routes.
