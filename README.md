# Build and run

## 1. Customize template(s)

Use the existing [go template](./templates/go), or use it as an example and replace it with your own template.
Read about the [template syntax](https://github.com/vologzhan/maker)

## 2. Build `maker_app` binary file

`frontend/dist` is not stored in git: build the frontend first, then the binary. `make build` copies `templates` and `frontend/dist` into `backend/embed` (only its `.gitkeep` is in git) and embeds them.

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
- `templates/maker` — maker-gui itself: its controllers and DTO in `backend/api/{controller,request,response}`
  and the API client in `frontend/src/api` are shown in the UI as the `maker-gui` service.
  This service can't be created, renamed or deleted. The sources are looked up in `MAKER_GUI_DIR`
  (by default the repository root in dev mode and `maker-gui` next to the binary otherwise).

maker-gui refuses to overwrite a file that was changed on disk after it had been read: the change is not
written and the sources are reloaded. After editing code in an editor press «↻ Reload from disk».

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

- `MAKER_SRC_DIR` — folder with projects for `make run-dev` (default: the folder next to the repository; a relative path is counted from the repository root);
- `PORT` — backend port (default `1551`);
- `VITE_PORT` — frontend dev server port (default `5173`);
- `MAKER_BACKEND_URL` — backend address that Vite proxies `/api` to (default `http://localhost:1551`).

For example, a test copy of the projects on other ports:

```sh
MAKER_SRC_DIR=/tmp/maker-test PORT=1552 make run-dev
VITE_PORT=5174 MAKER_BACKEND_URL=http://localhost:1552 make run-front
```

Frontend checks: `npm run check` and `npm test` in `frontend/`. The built frontend (`frontend/dist`) is not
committed: only `frontend/dist/.gitkeep` is kept. The Go module is in `backend/` (`go.mod`, `main.go`); run
`go` commands there, or use `make`. `backend/embed` is filled by `make build` and is not committed except `.gitkeep`.

## Changing maker-gui's own API

Controllers, endpoints and DTO of maker-gui are created with maker itself (through the running maker-gui:
the UI or its API), not by hand. Only the bodies written by hand are kept by maker: it adds, removes and
renames functions but never rewrites a handler body or a factory body. The link window warns which endpoints
and hand-written methods are affected by a change.

### Layout

- `backend/api/controller/<controller>/` — one folder per controller: a file per endpoint operation
  (`create.go`, `update.go`, `delete.go` with `Handle`) and `di.go` with the routes. `backend/api/controller/di.go` registers all of them.
- `backend/api/request/<file>.go` and `backend/api/response/<file>.go` — the DTO of one file (group of DTO);
  `<file>_factory.go` holds `New<Name>()` and hand-written methods such as `Validate`.
- `frontend/src/api/controller/<controller>.ts`, `frontend/src/api/request/<file>.ts`, `frontend/src/api/response/<file>.ts`
  and `index.ts` in `request/` and `response/` — the TypeScript client; it must match what maker writes.

Request and Response are separate sets of named DTO for the whole service. One DTO can be used by several
endpoints of the same section (Request or Response), in any controller. Deleting a DTO keeps its endpoints:
the endpoint's Request or Response becomes empty (`http.Empty`), and the link window lists them first.

A field of type `object` points to a DTO of the same section. Recursion is allowed only through an array or an optional field.

### Request field sources

A Request field has four checkboxes: `path`, `header`, `body`, `query`. Nothing is checked means the value comes from nowhere.
The priority is path → header → body → query: a lower source never overwrites a higher one. Echo's `Bind` does not
follow this order and does not read headers, so `util/http` has its own binding. A header name is typed by hand (by default
it is taken from the field name: `user_id` → `User-Id`). A new field is `query` if its DTO is used only by GET or DELETE
endpoints, otherwise `body`. A field without `body` gets `json:"-"`, so JSON does not fill it by Go field name.
An array of objects in a header is not supported: the browser joins repeated headers with commas.

Limit: tags that maker does not know (for example `validate:"required"` or `json:"x,omitempty"` written by hand)
are dropped from a field when maker rewrites it: any edit of the field rewrites its tags without them.

### Regenerating

Restart `make run-dev` to pick up new routes.

The TypeScript files must stay exactly what maker writes; `TestSelfSourcesComplete` and `TestSelfIsTemplateOutput`
check this. If a derived value has drifted (a type, a source or a route edited by hand in Go), rewrite the files:

```sh
cd backend && go test ./api/controller -run TestSelfIsTemplateOutput -regenerate
```

A DTO or a field added to the Go file by hand is not added to TypeScript this way: create it through maker.
