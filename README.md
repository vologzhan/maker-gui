# Build and run

## 1. Customize template(s)

Use the existing [go template](./templates/go), or use it as an example and replace it with your own template.
Read about the [template syntax](https://github.com/vologzhan/maker)

## 2. Build `maker_app` binary file

```sh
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
- `templates/maker` — maker-gui itself: its `backend/controller`, `backend/request` and `backend/response`
  are shown in the UI as the `maker-gui` service. The sources are looked up in `MAKER_GUI_DIR`
  (by default the current folder in dev mode and `maker-gui` next to the binary otherwise).
  They are read-only unless maker-gui is started with `MAKER_SELF_EDIT=1`.

maker-gui refuses to overwrite a file that was changed on disk after it had been read: the change is not
written and the sources are reloaded. After editing code in an editor press «↻ Перечитать».

# Run dev

Projects will be searched in path `../`

Clone this repository to directory with your projects and run:

```sh
make run-dev
```
