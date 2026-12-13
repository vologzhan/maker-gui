FRONTEND_DIR=frontend
EMBED_DIR=backend/embed

build:
	find $(EMBED_DIR) -mindepth 1 -maxdepth 1 ! -name .gitkeep -exec rm -rf {} +
	cp -rL templates $(EMBED_DIR)/templates
	cp -rL $(FRONTEND_DIR)/dist $(EMBED_DIR)/dist
	cd backend && go build -o ../maker_app

run-dev:
	cd backend && go run -tags dev .

build-front:
	cd $(FRONTEND_DIR) && npm run build

run-front:
	cd $(FRONTEND_DIR) && npm run dev -- $(VITE_FLAGS)

npm-install:
	cd $(FRONTEND_DIR) && rm -rf node_modules && npm install
