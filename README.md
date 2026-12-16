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

# Links between services

Services in the projects folder can refer to each other: through EK columns in the database and through clients in the code.
Services created before these features have no Clients section, but EK columns work in them.

## EK columns

An `ek` column sits next to an `fk` column in an entity and points to the primary key of a table in another service.
The column type (int or uuid) and the target are taken from that primary key: the target table must have a single
int or uuid primary key, otherwise saving fails with an `ek_table` error. A service cannot point to itself.

In the database an EK is an ordinary column: no `REFERENCES` and no index. The link is kept in the maker comment of the
entity, as for `fk`: `maker:type_db=…,ek=service|table|column`. The table page shows the EK columns of other services that point to it («Used by»).

## Clients

A client is a Go package in `client/<name>/` that calls another service over HTTP. There are two kinds:

- **Client to a service** — the source is another service of the projects folder that has an API section (maker-gui itself is never a source).
  Its endpoints and DTO are copied from the source. The address is `<NAME>_URL` in `.env` and `.env.example`, for example
  `USER_SERVICE_URL=http://localhost:<HTTP_PORT of the source>`. You can edit it by hand.
- **Manual client** — you create its endpoints, DTO and address in maker-gui. The address is typed in the UI. It is not linked to any source.

There is no authentication for clients: no tokens and no header settings. User headers `X-Pet-Yes-*` are not forwarded.

### Using a client in an endpoint

The configuration is wired as `main.go` → `client.New(env.Clients())` → `controller.New(server, rep, clients)` → `New` of the controller.
Add the client to the endpoint's struct by hand and set it in the `di.go` of the endpoint's controller:

```go
type Probe struct {
	Users *user_service.Client
}
```

```go
Users: clients.UserService,
```

A call returns `*http.ResponseError` (`Method`, `URL`, `Status`, `Body`) for a 4xx or 5xx response. Other errors
(network failure, timeout, bad address) are returned as they are. `http` here is `<module>/util/http`, not `net/http`:

```go
var re *http.ResponseError
if errors.As(err, &re) {
	return &response.Probe{Status: re.Status}, nil
}
return nil, err
```

### Address, timeout and retries

- The address is `<NAME>_URL` in `.env` (read in `util/env/viper.go` at start).
- Timeout and retries are set in the UI for the whole client and can be overridden for each endpoint. Defaults: 10 seconds and 0 retries.
  They are stored in the Go code, not in `.env`. Timeout applies to each attempt. Cancelling the request context stops the call.
- A retry happens after a network error, a timeout or a 5xx response, with a short pause (100 ms). A 4xx response is not retried.
- POST and PATCH: the client-level retries do not apply to them. Only the retries set on that endpoint do. The UI shows a hint about it.

### Comments and hand-written code

Do not delete these maker comments:

- `// maker:source=<service>` above `type Client struct` in `client/<name>/di.go` — without it the client becomes manual:
  maker-gui stops comparing it with the service and no longer updates it; its endpoints and DTO are then edited by hand.
- `ek=<service>|<table>|<column>` in the entity comment of an EK column — without it the column becomes an ordinary
  int or uuid column: the link to the target table is lost, so the table page no longer shows it in «Used by» and
  changes of the target's primary key no longer follow it.
- `// maker:endpoint=…` above a method in client code — without it the method is not linked to its endpoint: **Update** deletes the method
  with its name, timeout and retries.
- `// maker:dto=…` above a DTO — without it **Update** deletes the DTO and creates a new one from the source with all its fields:
  the field selection and hand edits are lost, the method points to the new DTO, and the DTO keeps its name unless the name is taken.
- `// maker:field=…` after a field — needed only when the field's name differs from the source (otherwise the name is the link).
  Without it **Update** deletes the field; path fields are added back.
- `// maker:keep-…` in `util/env/viper.go` and `client/di.go` (`Config{}`, `Clients{}`) — without it an empty list
  cannot be read back after gofmt.

Code written by hand in a client file, without a reference to the source
(a method, DTO or field), is treated as a difference from the source: **Update** removes it. Manual clients are not affected.

### Outdated clients and updates

If the source was changed outside maker-gui, the client is marked «outdated» and the UI shows which methods and fields differ.
The client code is rewritten only by «↻ Update client».

A change to an endpoint or DTO in a service is made through the link window, which lists the clients of other services
that use it. After confirmation the files of all affected services are written together. When an endpoint is renamed,
«Rename» (default) or «Keep» can be chosen in the window; «Keep» keeps the old name and updates the path, HTTP method and fields.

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

Rules for hand-written code:

- A Request or Response is never created with a struct literal (`&response.ClientCreate{...}`): only through its
  factory `request.New<Name>(...)` / `response.New<Name>(...)`. The factory takes what the DTO is built from
  (`errs models.FieldErrors`, `list *models.LinkList`, a repository node…) and fills the fields; the controller only
  calls it. Change the factory's parameters and body by hand when needed, maker keeps them. Requests that come
  from HTTP are filled by `util/http`.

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
