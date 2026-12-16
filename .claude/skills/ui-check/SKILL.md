---
name: ui-check
description: Скриншоты интерфейса maker-gui на одинаковых тестовых данных во временной папке (headless Chromium через Playwright). Используй, чтобы визуально проверить вёрстку после правок фронтенда — страницы сервиса, контроллеров, endpoint, таблиц, меню дерева и блок «Docker» после docker compose up -d.
---

# ui-check

Скрипт `frontend/scripts/ui-check.mjs` поднимает свой dev-бекенд и vite на копии исходников,
заполняет её через API и снимает скриншоты. Настоящий репозиторий, dev-сервер пользователя
(порты 1551/5173) и его docker-контейнеры не затрагиваются.

## Запуск

```bash
cd frontend   # из корня репозитория maker-gui
npm run ui-check -- <папка для скриншотов, путь относительно frontend/> [кадр...]
# или: node scripts/ui-check.mjs <папка> [кадр...]
```

Кадры — имена из таблицы ниже, полностью (`03-menu-service`) или по номеру до дефиса
(`03` → `03-menu-service`, `13` → только `13-page-entity`). Без кадров снимаются все. С кадрами сценарий
идёт по тем же шагам, но сохраняет только указанные и останавливается после последнего из них:
кадры до docker-шагов (15a и дальше) снимаются за секунды. Неизвестное имя — ошибка до запуска
со списком всех кадров. Снимай только нужные кадры.

Папку для скриншотов бери вне репозиториев (scratchpad или папка `tests/` задачи).
Прогон занимает 15–60 секунд (дольше, если go собирает бекенд с нуля). Код выхода: 0 — все
скриншоты сняты; 1 — ошибка (в stderr — причина и последние строки логов `make run-dev`/`make run-front`);
130/143 — прерван сигналом.

Затем открой PNG инструментом Read и посмотри на них сам.

Требования: docker с образом `postgres:18` (или доступ к Docker Hub), `go`, `make`, установленный
`frontend/node_modules` (`npm install`; браузер Playwright — из `~/.cache/ms-playwright`, версия
`playwright` в package.json зафиксирована под chromium-1234).

## Что делает

1. Временная папка `mktemp` (`/tmp/uicheck-XXXXXX`), в ней `src/`:
   - копии соседних папок `maker-*` (рядом с репозиторием maker-gui, кроме самого maker-gui) и `maker` без `.git` и `node_modules`;
   - копия исходников maker-gui, которые читает набор `maker`: `backend/` (с `go.mod` и `go.sum`), `frontend/src/api/`
     (replace `../maker`, `../maker-common` указывают на соседние копии).
2. `make run-dev` (`PORT`, `MAKER_SRC_DIR=<tmp>/src`, `MAKER_GUI_DIR=<tmp>/src/maker-gui`) и
   `make run-front` (`VITE_PORT`, `MAKER_BACKEND_URL`) на свободных портах; ждёт ответа `/api/tree` и vite.
3. На каждый создаваемый шаблон (`templates` из `/api/tree`, сейчас `go`) — сервис
   `uicheck-<5 случайных букв>-<шаблон>`. Данные одинаковые, меняется только суффикс имени:
   - контроллер `product` (путь `/api/product`);
   - файлы Response `product` с Dto `tag` (`label: string`, `weight: float` необязательное) и `search_result`
     (`items: tag[]` object-поле массива, `total: int`, `created_at: datetime` необязательное);
   - файл Request `product` с Dto `search_query`: `query: string` (body), `limit: int` необязательное (query),
     `user_id: string` (header, заголовок `User-Id`);
   - endpoint `search` (POST `/search`) с Request `search_query` и Response `search_result`; endpoint `archive` (GET) без Dto;
   - таблица `tag` с самоссылкой `parent_id → tag` (обратная связь — условное имя, «change me»);
   - таблица `product`: колонки `id` (создаётся шаблоном), `title string(255)`, `price float NULL`, `created_at datetime`,
     `owner_id` EK на таблицу `user` сервиса `<имя>-users`, после перечитывания — `sku string(64)` (перечитывание забывает миграцию);
   - сервис-источник `<имя>-users`: контроллер `user` с endpoint `get` (GET `/:id`: path `id`, query `verbose`, header `Token`,
     ответ `user` с вложенным `profile`) и `archive`; таблица `user` (`name`, `email` NULL);
   - сервис-источник `<имя>-billing`: контроллер `billing`, endpoint `charge` (POST `/charge`, body `amount`, ответ `receipt`
     с полями `id` и `paid`); поле `paid` убирают из Go-файла мимо maker-gui и перечитывают: клиент устаревает;
   - endpoint `ping` у `-users` (в клиенте выбран): его Response — черновик Dto `card`, записанный после ссылки, поэтому ссылка ждёт выбора (кадры 19e–19g);
   - клиенты основного сервиса: к `-users` (выбраны `get` и `ping`, поле `email` снято), к `-billing` (устаревший), ручной `payments` с endpoint `refund`.
   Шаблон `maker` создать нельзя — показывается копия maker-gui.
4. В `.env` тестового сервиса — свободный `POSTGRES_PORT`.
5. Скриншоты (окно 1680×1000, раскрыт только тестовый сервис).
6. Уборка — всегда, при успехе, ошибке и SIGINT/SIGTERM/SIGHUP: закрыть браузер, остановить группы процессов
   make, `docker compose down -v --remove-orphans` в каждой папке `uicheck-*`, удалить временную папку.
   Скриншоты остаются.

## Скриншоты

При нескольких создаваемых шаблонах — подпапка на шаблон.

| Файл | Что на нём | TASK |
|---|---|---|
| 01-page-service | страница сервиса: заголовок, шаблон, разделы, «Docker» до up (серый индикатор у заголовка и в дереве) | 6, 7, 8, 9, 13 |
| 01b-hover-row-section | наведение на строку раздела: подсвечена строка | — |
| 02a-menu-services | контекстное меню корня «Services»: «Add service» | — |
| 02-dialog-service | окно «Add service» из меню корня «Services»: имя и шаблон, «Создать» недоступна при пустом имени | №20 |
| 03-menu-service | контекстное меню сервиса: группа «Migration» с «Apply migrations» (серый, если непримененной миграции нет), группа «Docker», последней — группа «Service» с Rename/Delete | 15, 16 |
| 04-menu-controllers | меню раздела «Контроллеры» | 14, 15 |
| 05-menu-controller | меню контроллера | 15 |
| 06-menu-endpoint | меню endpoint | 15 |
| 07-menu-entities | меню раздела «Таблицы» | 15 |
| 08-menu-entity | меню таблицы: только Rename/Delete, колонки добавляются на странице | 15 |
| 09a-page-controllers-collapsed | страница раздела контроллеров при открытии: строки свёрнуты, в строке путь и число endpoint | — |
| 09-page-controllers | страница раздела контроллеров, строки раскрыты: у контроллера поля name и path, под ним таблица endpoint (name, method, префикс контроллера + path) | 2, 3, 9, 14 |
| 09b-hover-remove-controller | наведение на корзину контроллера: подсвечен весь блок с его endpoint | — |
| 09c-hover-remove-endpoint | наведение на корзину endpoint: подсвечена его строка | — |
| 09f-controller-path-empty | путь контроллера стёрт: «not filled» под полем, поле не съехало вверх, ниже всё сдвинулось вниз; в дереве красная волна у контроллера и родителей | — |
| 09d-dialog-controller-path | окно создания контроллера: путь `/api/order-item` заполняется при вводе имени | — |
| 10-page-controller | страница контроллера: endpoints, типы DTO | 2–5, 9, 12, 14 |
| 10e-page-controller-path-follows | страница контроллера: путь меняется при вводе имени, до сохранения | — |
| 10c-hover-remove-page | наведение на корзину в заголовке: подсвечена вся страница | — |
| 10f-dialog-remove-controller | окно удаления контроллера со связями: группы Dto с Keep/Delete, кто использует (контроллер / endpoint) | — |
| 11-page-endpoint | страница endpoint: префикс пути, request/response, чекбоксы | 2–5, 9, 11, 12 |
| 11e-page-endpoint-path-follows | страница endpoint: путь `/search-all` меняется при вводе имени | — |
| 11c-page-endpoint-empty-path | endpoint с пустым путём: путь не помечен «не заполнено», строка не съезжает (FAQ 26) | — |
| 11d-page-endpoint-bad-path | ошибка пути 400: красная рамка суффикса, строка не сдвинута (ревью раунд 3, №5) | — |
| 16a-page-api | раздел API: подразделы Controller, Request, Response со счётчиками и переходом | 15.4 |
| 16b-page-request | раздел Request: файлы свёрнуты (имя, число Dto); «+ File» под списком | 15.5, 17, 35 |
| 16c-page-file | файл: имя и Dto сворачиваемыми блоками; «+ Dto» под списком | 17, 35 |
| 16d-page-dto | Dto: имя, File с переходом, таблица полей (источники и заголовок `User-Id` у поля `user_id`), «Used by» с переходом к endpoint | 36, 37 |
| 12a-page-entities-collapsed | страница раздела таблиц при открытии: строки свёрнуты (с ошибкой — раскрыты), в строке пометка m2m и число колонок | — |
| 12-page-entities | страница раздела таблиц, строки раскрыты: под каждой таблицей колонки без заголовка «Columns» (связи — только на странице таблицы); в дереве красная волна у product (пустой FK) и его родителей, жёлтая у tag («change me») | 2, 3, 9 |
| 12c-hover-remove-entity | наведение на корзину таблицы в списке: подсвечена вся таблица с колонками | — |
| 12d-entity-collapsed | первая таблица в списке свёрнута щелчком по строке | — |
| 12b-dialog-m2m | диалог «+ many-to-many»: выбор двух таблиц | fk-column FAQ 57 |
| 13-page-entity | страница таблицы: колонки, чекбоксы NULL/PK | 2–5, 9, 12 |
| 13d-hover-remove-column | наведение на корзину колонки: подсвечена строка | — |
| 13e-hover-row-column | наведение на строку колонки (не на корзину): подсвечена строка | — |
| 13f-page-entity-self-ref | таблица tag: связи самоссылки, «change me» под полем имени | — |
| 13h-goto-table | после «Перейти к таблице» у связки product_tag: открыта таблица tag | TASK 1 |
| 14-page-service-maker | фиксированный сервис maker-gui (шаблон maker) | 6, 7 |
| 14b-menu-service-maker | контекстное меню maker-gui: действий нет — заглушка «No actions» | — |
| 17-page-clients | раздел Clients: список клиентов и «+ Client» | — |
| 17a-menu-clients | меню раздела Clients: «Add client» | — |
| 17b-dialog-create-client | окно «Add client»: выбор вида (источники и «Manual client»), Name, URL | — |
| 17c-dialog-client-url-error | окно «Add client», Manual client, адрес «not an url»: ошибка под полем URL | — |
| 18-page-client-service | клиент к сервису: адрес, таймаут, повторы; endpoint `get` отмечен (POST — подсказка о повторах); поле `email` снято | — |
| 18a-client-endpoint-settings | таймаут 2500 и повторы 2 у отмеченного endpoint сохранились после перезагрузки страницы | — |
| 18d-client-endpoint-bad-timeout | таймаут `-5`: «must be greater than 0» под полем, клиент в дереве — черновик (курсив) | — |
| 18b-page-client-stale | устаревший клиент: список изменённого в источнике и кнопка «Update client» | — |
| 18c-page-client-manual | ручной клиент `payments`: адрес, endpoint `refund`, Requests и Responses | — |
| 18e-page-client-manual-method | метод `refund` ручного клиента: без поля префикса пути (Group path), путь в одну строку | — |
| 19-page-endpoint-used-by | endpoint `user/get` источника: «Used by» с клиентом «сервис / клиент» | — |
| 19a-page-table-used-by | таблица `user` источника: «Used by» с EK `product / owner_id` | — |
| 19b-page-table-ek | таблица `product`: колонка `owner_id` «EK int» с таблицей `user` | — |
| 19c-dialog-linked-services | переименование таблицы `user`: окно «Other services will change», строка «Service: …» | — |
| 19d-dialog-change-endpoint | смена метода endpoint `get`: окно «Change endpoint» с «Service: …» | — |
| 19e-page-endpoint-review | endpoint `ping` источника: Response `card` с ошибкой «Other services will change…» и кнопкой «Review changes» под полем | — |
| 19f-dialog-review-endpoint | после клика «Review changes» — окно «Change Dto of endpoint?» с «Service: …, … / user_ping: changed» | — |
| 19g-endpoint-review-done | после «Change»: ошибка под полем пропала, Response остался `card`; файл клиента `ping` содержит `CardResponse` (проверяет скрипт) | — |
| 15a-containers-starting | пока идёт docker compose up -d --wait: жёлтый индикатор у заголовка «Docker» и в дереве | — |
| 15-containers-up | «Docker» после нажатия docker compose up -d (зелёный индикатор) | 8, 13 |
| 13g-migration-block | страница сервиса: блок «Migration» (имя, UP/DOWN, «Apply migrations»), в дереве «New migration» и жёлтый пунктир у сервиса | — |
| 16-containers-down | «Docker» после нажатия docker compose down | 8, 13 |
| 17-migration-applied | «Apply migrations» при остановленном docker: бекенд поднимает его на время миграции и останавливает; «No new migration» или ошибка красным, в дереве красная волна | — |

## Если что-то осталось

Уборку нельзя выполнить только при SIGKILL (kill -9, жёсткое завершение терминала). Проверка и ручная уборка:

```bash
docker ps -a --filter name=uicheck-        # контейнеры
docker volume ls --filter name=uicheck-    # тома
ls -d /tmp/uicheck-*                       # временные папки
# убрать: в каждой /tmp/uicheck-*/src/uicheck-* — docker compose down -v; затем rm -rf /tmp/uicheck-*
# процессы скилла (не dev-сервер пользователя): grep -l 'MAKER_SRC_DIR=/tmp/uicheck\|MAKER_BACKEND_URL' /proc/[0-9]*/environ 2>/dev/null
#   затем kill -TERM -<pgid> найденных групп (ps -o pgid= -p <pid>)
```

## Как дополнять

Новый экран — в функцию `shoot` скрипта (`open(page, base, path)` по пути из имён, как в URL-хэше,
или щелчок/правый щелчок по строке дерева) и строка в таблицу выше. Новые тестовые данные — в `seedService`.
