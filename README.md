# go-mon

Демонстрационный стек наблюдаемости на Go. Caddy отдаёт «Северную сагу», интерактивную экспозицию об эпохе викингов, а приложение пишет посещения в PostgreSQL и ведёт отдельный счётчик в Redis. Prometheus собирает метрики Go и Redis, Alloy передаёт логи контейнеров в Loki, Grafana показывает дашборды и даёт доступ к логам.

## Экспозиция «Северная сага»

На главной странице можно выбрать один из шести периодов 800–1100 годов, сравнить двух персонажей и открыть в крупном размере иллюстрации предметов и сцен. В каждой галерее по три художественные реконструкции с пояснениями. HTML, стили, шрифты и изображения встроены в бинарь Go и обслуживаются через Caddy. Для работы экспозиции достаточно запустить проект по инструкции ниже.

## Запуск на Ubuntu 26.04 LTS

Команды выполняются в Bash на Ubuntu Desktop или Ubuntu Server. Блок установки Docker также подходит для Ubuntu 26.10, поскольку APT выбирает репозиторий по коду установленного выпуска. [Поддерживаемые выпуски Ubuntu в документации Docker](https://docs.docker.com/engine/install/ubuntu/#os-requirements)

### Установить Docker Engine и Compose

Если `docker info` уже показывает работающий движок и `docker compose version` выводит версию 2.24.4 или новее, переходите к запуску проекта. Если Docker уже стоит из репозитория Ubuntu и вы хотите перейти на пакеты Docker, сначала сверьте список конфликтующих пакетов. [Установка Docker Engine на Ubuntu](https://docs.docker.com/engine/install/ubuntu/#uninstall-old-versions)

На чистой Ubuntu добавьте официальный APT-репозиторий Docker и установите движок с Compose и Buildx. [Установка из APT-репозитория Docker](https://docs.docker.com/engine/install/ubuntu/#install-using-the-apt-repository)

```bash
sudo apt update
sudo apt install -y ca-certificates curl
sudo install -d -m 0755 /etc/apt/keyrings
sudo curl -fsSLo /etc/apt/keyrings/docker.asc https://download.docker.com/linux/ubuntu/gpg
sudo chmod 0644 /etc/apt/keyrings/docker.asc

ubuntu_suite=$(. /etc/os-release && printf '%s' "$VERSION_CODENAME")
ubuntu_arch=$(dpkg --print-architecture)
sudo tee /etc/apt/sources.list.d/docker.sources >/dev/null <<EOF
Types: deb
URIs: https://download.docker.com/linux/ubuntu
Suites: $ubuntu_suite
Components: stable
Architectures: $ubuntu_arch
Signed-By: /etc/apt/keyrings/docker.asc
EOF

sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
sudo systemctl enable --now docker
```

Чтобы выполнять команды ниже без `sudo`, добавьте своего пользователя в группу `docker`. Участники этой группы получают доступ к Docker с правами уровня root. [Права доступа к Docker Engine](https://docs.docker.com/engine/install/linux-postinstall/)

```bash
sudo usermod -aG docker "$USER"
```

Выйдите из сеанса и войдите снова. На сервере переподключитесь по SSH. Проверьте Docker под тем пользователем, который будет запускать проект.

```bash
docker info --format '{{.OSType}}'
docker compose version
docker run --rm hello-world
```

Первая команда должна вывести `linux`, последняя — сообщение `Hello from Docker!`.

### Поднять проект

Перенесите на Ubuntu папку проекта с текущими изменениями или клонируйте ветку GitHub, куда они уже отправлены. Откройте каталог с `docker-compose.yml` и `.env.example`. Docker соберёт Go-бэкенд и запустит PostgreSQL и Redis в контейнерах. Ansible используется при серверном деплое через GitHub Actions. Для первой сборки нужен доступ к Docker Hub и прокси Go.

```bash
cd /path/to/DevOps
test -f .env || install -m 600 .env.example .env
docker compose config --quiet && docker compose up -d --build --wait --wait-timeout 180
docker compose ps
```

Замените `/path/to/DevOps` на путь к папке проекта. Откройте [сайт](http://127.0.0.1:8080/) и [Grafana](http://127.0.0.1:3000/). В свежей установке с настройками из шаблона используйте `admin` и `local-grafana-change-me`. В меню **Dashboards** откройте папку **go-mon** с дашбордами **Overview**, **Go Backend**, **go-mon HTTP**, **Redis**, **Containers** и **Logs**. Для метрик контейнеров включите профиль `linux-metrics`.

### Открыть сайт и Grafana с другого компьютера

Для **server101** с портами из `server101.env.example` запустите в PowerShell из корня проекта следующую команду. Укажите свой логин Ubuntu.

```powershell
.\scripts\connect-server101.ps1 -UserName admin1
```

Скрипт находит server101 в Tailscale и использует сохранённый ключ хоста для его Tailscale IPv4. При первом подключении сверьте ключ сервера с администратором и сохраните его через обычный SSH. Если Tailscale SSH запросит подтверждение, откройте ссылку из терминала. Оставьте окно открытым и перейдите в [Overview](http://127.0.0.1:13000/d/overview) или [Prometheus](http://127.0.0.1:19090). Для остановки нажмите Ctrl+C. Другой туннель на этих портах нужно предварительно закрыть.

Overview показывает последние 30 минут и обновляется каждые 30 секунд. Карточка главной страницы считает успешные GET-запросы к `/` с запуска Go, включая повторные открытия. График ниже показывает среднее число таких запросов в минуту. Проверки `/ready` вынесены отдельно. Время ответа самой главной страницы смотрите в разделе go-mon HTTP.

Для шкал CPU, памяти и диска, а также истории контейнеров нужен профиль `linux-metrics`. Шкалы желтеют при 75% и краснеют при 90%. На временной шкале зелёный цвет означает, что cAdvisor видел контейнер менее минуты назад, красный означает устаревшие данные. Если наблюдений нет 30 минут, появляется пробел. Для оценки готовности приложения используйте `/ready`. В Logs можно выбрать сервис. Меню «Все разделы» сохраняет выбранный интервал времени.

При открытом туннеле запустите в PowerShell из корня проекта `python scripts/check-dashboard-queries.py`. Скрипт проверяет PromQL через локальный порт 19090 с окном в пять минут. Результат 2/3 означает два конечных значения из трёх рядов. EMPTY означает отсутствие рядов. В CI используется порт 9090, ошибки исполнения запросов останавливают проверку.

Если проект работает на удалённом Ubuntu Server, откройте SSH-туннель с компьютера, на котором будете пользоваться браузером. Замените `deploy@server.example.com` на свой SSH-логин и адрес сервера. Для нестандартного SSH-порта добавьте `-p НОМЕР_ПОРТА`.

```bash
ssh -N -L 8080:127.0.0.1:8080 -L 3000:127.0.0.1:3000 \
  -L 9090:127.0.0.1:9090 deploy@server.example.com
```

Пока SSH-соединение открыто, используйте локальные адреса сайта, Grafana и Prometheus в браузере. Если вы меняли порты в `.env`, подставьте соответствующие номера в команду. Так же можно открыть сервисы после деплоя через GitHub Actions.

## Что отредактировать

| Где | Когда и что изменить |
| --- | --- |
| `.env` | При первом локальном запуске достаточно значений из `.env.example`. На сервере задайте разные пароли `POSTGRES_PASSWORD`, `REDIS_PASSWORD`, `GRAFANA_ADMIN_PASSWORD`. При необходимости поменяйте `GRAFANA_ADMIN_USER`. Храните `.env` отдельно от Git. |
| `.env` | При конфликте портов измените `SITE_PORT`, `BACKEND_PORT`, `GRAFANA_PORT`, `PROMETHEUS_PORT`, `LOKI_PORT` или `ALLOY_PORT` и подставьте соответствующие порты в URL ниже. |
| `.env` | При переносе существующих данных укажите прежнее имя проекта в `COMPOSE_PROJECT_NAME` и сохраните настройки PostgreSQL из прежнего запуска. Для свежего запуска имя проекта по умолчанию `go-mon`. |
| `.env`, Cloudflare | Для внешнего сайта установите `TUNNEL_TOKEN`, включите профиль `tunnel` и настройте происхождение `http://caddy:8081` в Cloudflare. |
| GitHub → **Settings → Environments → production** | Для деплоя заполните адрес, SSH-пользователя, порт и два секрета из раздела про сервер. |
| `ansible/inventory/hosts.ini` | При ручном запуске Ansible со своего Linux-компьютера раскомментируйте пример и укажите свой сервер. GitHub Actions берёт адрес из `DEPLOY_HOST`. |

Переменные `POSTGRES_USER`, `POSTGRES_DB` и `POSTGRES_PASSWORD` инициализируют пустой том PostgreSQL. Для уже созданной базы меняйте роль и пароль средствами PostgreSQL, а затем синхронно обновляйте `.env`. Начальный логин и пароль Grafana тоже задаются при создании её базы. Для существующей Grafana используйте текущую учётную запись и меняйте пароль в интерфейсе.

## Как проверить работу

| Адрес по умолчанию | Ожидаемый результат |
| --- | --- |
| [8080](http://127.0.0.1:8080/) | Сайт через Caddy. GET главной страницы добавляет визит. |
| [8080/admin](http://127.0.0.1:8080/admin) | Число визитов из PostgreSQL и Redis. |
| [5001/health](http://127.0.0.1:5001/health) | Процесс отвечает `{"status":"ok"}`. |
| [5001/ready](http://127.0.0.1:5001/ready) | HTTP 200 и `{"status":"ok"}`, если доступны обе базы. |
| [5001/db](http://127.0.0.1:5001/db), [5001/redis](http://127.0.0.1:5001/redis) | Версия PostgreSQL и счётчики. |
| [5001/metrics](http://127.0.0.1:5001/metrics) | Метрики Go и HTTP в формате Prometheus. |
| [9090/targets](http://127.0.0.1:9090/targets) | `prometheus`, `backend-go`, `redis-exporter` получают статус `UP` после опроса. |
| [3000](http://127.0.0.1:3000/) | Дашборды Grafana и вкладка **Explore** с источниками Prometheus и Loki. |
| [3100/ready](http://127.0.0.1:3100/ready), [12345/graph](http://127.0.0.1:12345/graph) | Готовность Loki и схема сборщика Alloy. |

В терминале Ubuntu сделайте несколько визитов и проверьте ответы приложения. Команды используют порты из шаблона. Если `curl` отсутствует, установите его через `sudo apt install curl`.

```bash
for i in {1..5}; do
  curl -fsS http://127.0.0.1:8080/ -o /dev/null || break
done
curl -fsS http://127.0.0.1:5001/ready && printf '\n'
curl -fsS http://127.0.0.1:5001/db && printf '\n'
curl -fsS http://127.0.0.1:5001/redis && printf '\n'
```

Для графиков дайте Prometheus собрать хотя бы два замера с интервалом 15 секунд. В Grafana откройте **Explore → Loki**, выберите последние 15 минут и выполните LogQL-запрос `{job="docker",service="caddy"}`. Для логов Go замените `caddy` на `backend-go`.

Запись о визите хранится в PostgreSQL, затем увеличивается отдельный счётчик Redis. При сбое Redis уже записанный визит сохраняется, а счётчики могут разойтись. PostgreSQL, Redis, Grafana, Prometheus и Loki используют именованные тома Docker.

## Остановка и диагностика

```bash
docker compose ps --all
docker compose logs --tail=100 backend-go postgres redis
docker compose logs --tail=100 caddy prometheus grafana loki alloy
docker compose up -d --build --wait --wait-timeout 180
docker compose down
```

- `Cannot connect to the Docker daemon` — проверьте `sudo systemctl status docker` и при необходимости запустите Docker через `sudo systemctl start docker`. Журнал сервиса доступен через `sudo journalctl -u docker -n 100 --no-pager`.
- `permission denied` при обращении к `/var/run/docker.sock` — проверьте `id -nG`. Если пользователя только что добавили в группу `docker`, выйдите из сеанса и войдите снова.
- `port is already allocated` — измените соответствующий порт в `.env` и повторите `up`.
- `password authentication failed` после обновления — проверьте имя проекта, существующий том PostgreSQL и прежние учётные данные. Для поиска старого тома выполните `docker volume ls --filter label=com.docker.compose.volume=postgres-data`, а его метки смотрите через `docker volume inspect ИМЯ_ТОМА`.
- Ошибка загрузки образа — проверьте доступ к `docker.io` и `ghcr.io`. Ошибка сборки зависимостей Go требует доступа к `proxy.golang.org` и `sum.golang.org`.
- `docker compose down` останавливает сервисы с сохранением томов. Опция `--volumes` удаляет данные стека и предусмотрена для одноразового окружения CI.

Для Go-тестов на машине с Go 1.27.5 или новее смотрите [инструкцию бэкенда](backend-go/README.md).

## CI/CD в GitHub

Workflow находится в `.github/workflows/ci-cd.yml`.

| Событие | Действия |
| --- | --- |
| Pull request | Проверка форматирования, зависимостей и `go vet`, запуск Go-тестов, сборка образа, подъём Compose и проверка приложения, обеих баз, Prometheus, передачи логов и всех дашбордов Grafana. |
| Push в `main` | Те же проверки, затем публикация проверенного Linux/AMD64-образа в GHCR с тегом `sha-<полный SHA коммита>`. Ссылка с digest появляется в сводке задания Publish. |
| **Actions → CI/CD → Run workflow** на `main` | С пустыми полями и выключенным `deploy` запускаются проверка и публикация. Для деплоя включите `deploy` и укажите полный `release_sha` успешного push в main и `release_digest` вида `sha256:…` из сводки публикации. После сверки с GHCR Ansible развернёт выбранный релиз. |

В тестовом стеке CI команда `python3 scripts/check-grafana.py` из корня проекта читает UID из `monitoring/grafana/dashboards/*.json`. Для каждого UID она проверяет через API Grafana на localhost:3000, что дашборд загружен автоматически. Для доступа используются переменные окружения `GRAFANA_ADMIN_USER` и `GRAFANA_ADMIN_PASSWORD`. Проверка загрузки не гарантирует наличие данных на графиках.

Чтобы включить CI/CD, отправьте изменения в свой репозиторий GitHub с включённым Actions. Публикация использует встроенный `GITHUB_TOKEN` с `packages: write`. Если пакет уже существует и GitHub вернул `permission_denied`, свяжите его с репозиторием и дайте репозиторию право записи в **Package settings → Manage Actions access**. [Публикация контейнеров через GitHub Actions](https://docs.github.com/en/actions/tutorials/publish-packages/publish-docker-images)

### Подготовить сервер для деплоя

1. Подготовьте Ubuntu Server 26.04 LTS на `x86_64` с Docker Engine и Compose по инструкции выше. При необходимости установите `sudo apt install openssh-server python3`. Пользователю деплоя нужны SSH-доступ, доступ к Docker и право записи в `/opt/observability-stack`. Проверьте под этим пользователем `docker info` и `docker compose version`. Workflow использует Ansible Core 2.21, который поддерживает системный Python 3.14 в Ubuntu 26.04. [Пакет Python в Ubuntu 26.04](https://packages.ubuntu.com/resolute/python3) и [матрица совместимости Ansible](https://docs.ansible.com/projects/ansible/latest/reference_appendices/release_and_maintenance.html#ansible-core-support-matrix)
2. Создайте каталог на сервере. Здесь `deploy` — пример имени SSH-пользователя.

   ```bash
   sudo install -d -o deploy -m 0750 /opt/observability-stack
   cd /opt/observability-stack
   umask 077
   nano .env
   chmod 600 .env
   ```

   Возьмите за основу `.env.example` и укажите свои пароли. В этом файле можно задать `COMPOSE_PROFILES=linux-metrics` для cAdvisor или `COMPOSE_PROFILES=linux-metrics,tunnel`, если нужен и внешний сайт. Сохраняйте одно имя Compose-проекта между релизами. Если проект уже запускался на сервере, остановите старый стек из его каталога без удаления томов.

3. Если образ GHCR приватный, войдите на сервере в реестр под SSH-пользователем. Примените GitHub classic PAT с `read:packages` и доступом к пакету. Для публичного образа этот вход можно пропустить. [Доступ к GitHub Container Registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)

   ```bash
   read -rs -p 'GHCR token: ' ghcr_token
   printf '\n'
   printf '%s' "$ghcr_token" | docker login ghcr.io -u YOUR_GITHUB_LOGIN --password-stdin
   unset ghcr_token
   ```

4. Добавьте публичную часть отдельного SSH-ключа для CI в `~/.ssh/authorized_keys` этого пользователя. В GitHub создайте environment `production` и заполните таблицу ниже. SSH-порт сервера должен быть доступен с раннера GitHub.

   | Тип | Имя | Значение |
   | --- | --- | --- |
   | Variable | `DEPLOY_HOST` | Имя или адрес сервера в Tailscale. |
   | Secret | `TS_OAUTH_CLIENT_ID` | Client ID для подключения GitHub Actions через OIDC. |
   | Secret | `TS_AUDIENCE` | Audience той же федеративной учётной записи Tailscale. |
   | Variable | `DEPLOY_USER` | SSH-пользователь, например `deploy`. |
   | Variable | `DEPLOY_PORT` | SSH-порт. Если пусто, используется `22`. |
   | Secret | `DEPLOY_SSH_KEY` | Приватный ключ для CI, включая строки `BEGIN` и `END`. Для входа из раннера нужен ключ без интерактивного запроса пароля. |
   | Secret | `DEPLOY_KNOWN_HOSTS` | Строка `known_hosts` с публичным ключом хоста, сверенным на самом сервере. Для нестандартного порта используется форма `[server.example.com]:2222`. |

5. Запустите **Actions → CI/CD → Run workflow**, выберите `main` и `deploy`. Укажите полный SHA успешного push в main и digest образа из сводки публикации этого коммита. Playbook загрузит настройки проекта и точную ссылку GHCR в `releases/<commit>-<digest>`, поднимет стек из этого каталога и обновит ссылку `/opt/observability-stack/current` после успешных проверок. Пароли сервисов читаются из серверного `.env`.

### Оповещения Telegram на server101

При имени хоста `server101` Ansible добавляет к двум общим правилам девять инфраструктурных и девять правил для контейнеров из [server101](monitoring/prometheus/server101/). На этом хосте нужны `COMPOSE_PROJECT_NAME=go-mon-next` и `COMPOSE_PROFILES=linux-metrics`. Prometheus находит `alertmanager:9093` через DNS в сети `go-mon-next_prometheus-net`. Перед сменой `current` Ansible проверяет вычисление всех 20 правил и обнаружение Alertmanager. При ошибке используется существующая процедура отката. На других хостах и при обычном локальном запуске остаются общие правила.

Действующий Alertmanager работает отдельным проектом в `~/nginx-docker/alertmanager` пользователя admin1. При обновлении основного стека оставьте его запущенным. Токен, ID чата и том Alertmanager остаются на сервере. Изменения в каталоге `current` вручную не переносятся между релизами. Выбирайте релиз, уже включающий эти настройки.

Для восстановления отдельного проекта используйте [Compose](ops/alertmanager/docker-compose.yml) и [шаблон Telegram](ops/alertmanager/alertmanager.yml.example). В каталоге проекта с правами 700 разместите `docker-compose.yml`, заполненный `alertmanager.yml` с числовым ID чата и файл `telegram-token` с токеном. Оба файла должны читаться UID 65534. Для первичной установки нужна уже созданная сеть основного проекта. Запускайте `sudo docker compose up -d` только из каталога Alertmanager. Не запускайте второй экземпляр при обычном деплое.

Проверка из корня репозитория в Bash на Ubuntu с портами server101:

```bash
python3 scripts/check-alerts.py
curl -fsS http://127.0.0.1:19093/-/ready
```

Эти команды не отправляют сообщений. Они проверяют вычисление правил, обнаружение получателя и его готовность. Доставка в Telegram зависит от токена, прав бота и доступа к сети. Полный отказ Prometheus или Alertmanager требует внешнего мониторинга. В CI профиль Linux использует временный приёмник без отправки в Telegram.

### Проверить сервер и откатить релиз

Новые релизы используют один сегментированный файл `docker-compose.yml`. Для просмотра состояния зайдите в каталог активного релиза. Чтобы открыть сайт или Grafana в браузере на другом компьютере, используйте SSH-туннель из раздела запуска на Ubuntu.

```bash
cd -P /opt/observability-stack/current
docker compose --env-file /opt/observability-stack/.env --env-file .release.env \
  -f docker-compose.yml ps
```

Для ручного отката на релиз с одним Compose-файлом найдите предыдущий успешный релиз в `/opt/observability-stack/releases/`. Замените `PREVIOUS_RELEASE` на полное имя каталога. Compose повторно использует тома того же проекта.

```bash
cd /opt/observability-stack/releases/PREVIOUS_RELEASE
docker compose --env-file /opt/observability-stack/.env --env-file .release.env \
  -f docker-compose.yml up -d --no-build --wait --wait-timeout 180 && \
ln -sfn "$PWD" /opt/observability-stack/current
```

Для ручного отката на релиз, развёрнутый до перехода на один Compose-файл, возьмите команду из README соответствующего коммита. В рабочей копии Git выполните `git show COMMIT_SHA:README.md`, подставив первые 40 символов имени каталога релиза вместо `COMMIT_SHA`.

Если новый релиз не проходит проверку и есть предыдущий успешный релиз, Ansible пробует его восстановить. Откат меняет версию контейнера и конфигурацию. Резервное копирование данных выполняется отдельно.

## Дополнительные профили

- **Метрики Ubuntu и контейнеров.** `docker compose --profile linux-metrics up -d --wait --wait-timeout 180`. Профиль включает cAdvisor для контейнеров и Node Exporter для CPU, памяти и файловых систем хоста. Правила срабатывания видны в [Prometheus → Alerts](http://127.0.0.1:9090/alerts).
- **Публичный домен через Cloudflare.** В панели Cloudflare создайте удалённо управляемый Tunnel, добавьте его токен в `.env` как `TUNNEL_TOKEN` и настройте публичный hostname с сервисом `http://caddy:8081`. Запустите `docker compose --profile tunnel up -d --wait --wait-timeout 180`. Через этот вход Caddy отдаёт экспозицию `/` и её ресурсы `/museum-assets/*`. `/admin`, `/metrics` и остальные маршруты возвращают 404.

Стек рассчитан на локальную разработку и демонстрацию на одном сервере. Мониторинг и служебные страницы привязаны к `127.0.0.1`. Для долговременной эксплуатации отдельно настройте резервные копии, хранение логов и контроль свободного места.
