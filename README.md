# Proxy Server

Хранит прокси и ротирует их сам перед исполнением запроса.

Состоит из трёх частей:
- Metrics
- Registry
- Proxy Server

## Конфиг

Указывать необходимо в файле `.env`.

| Название параметра     | Описание                                                                                                         |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `PORT`                 | Порт Proxy Server                                                                                                |
| `REGISTRY_PORT`        | Порт Registry                                                                                                    |
| `METRICS_PORT`         | Порт Metrics                                                                                                     |
| `POSTGRES_DB`          | Название БД в Postgres                                                                                           |
| `POSTGRES_USER`        | Имя пользователя в Postgres                                                                                      |
| `POSTGRES_PASSWORD`    | Пароль в Postgres                                                                                                |
| `POSTGRES_HOST`        | Хост Postgres. Не неужно указывать, если используется docker compose                                             |
| `POSTGRES_PORT`        | Порт Postgres. Не нужно указывать, если используется docker compose                                              |
| `REDIS_CONN`           | Строка для подключения к Redis в формате `host:port`. Не неужно указывать, если используется docker compose      |
| `REDIS_PASSWORD`       | Пароль Redis                                                                                                     |
| `REDIS_DB`             | База данных Redis (число). Не неужно указывать, если используется docker compose                                 |
| `KAFKA_HOSTS`          | Список брокеров Kafka через запятую в формате `host:port`. Не неужно указывать, если используется docker compose |
| `TRAFFIC_KAFKA_TOPIC`  | Имя топика Kafka для подсчёта трафика                                                                            |
| `PROXY_MARKET_API_KEY` | API ключ от Proxy Market                                                                                         |
| `PASSWORD`             | Пароль от приложения для доступа к REST API. Указывается в заголовке `Authorization`                             |

## API

### Proxy Server

Используется подключение как к прокси: `http://account:password@host:port`. 

Фильтры указываются в Proxy Headers. Доступные фильтры прокси:
- `X-Proxy-Type` *(server, mobile, resident; по умолчанию resident)*
- `X-Proxy-Source` *(proxy.market; по умолчанию любой)*
- `X-Proxy-Country` *(По умолчанию ru)*
- `X-Proxy-Rotation` *(everyRequest или то, что указано в комментарии)*

### Registry

| Метод и путь                     | Тело запроса или параметры запроса                                                                  | Описание                                   |
| -------------------------------- | --------------------------------------------------------------------------------------------------- | ------------------------------------------ |
| `GET /accounts`                  | -                                                                                                   | Получить список аккаунтов                  |
| `POST /accounts`                 | Body: `{"login": "", "password": ""}`                                                               | Создать новый аккаунт                      |
| `POST /accounts/{login}/refresh` | Body: `{"password": ""}`                                                                            | Указать новый пароль для аккаунта          |
| `DELETE /accounts/{login}`       | -                                                                                                   | Удалить аккаунт                            |
| `GET /proxies`                   | Query Params: `type` (*server, mobile, resident*), `country`, `rotation`, `source` (*proxy.market*) | Получить список прокси (можно с фильтрами) |

### Metrics

| Метод и путь           | Тело запроса или параметры запроса | Описание               |
| ---------------------- | ---------------------------------- | ---------------------- |
| `GET /metrics/traffic` | -                                  | Метрика для Prometheus |


## Основные зависимости

| Название             | Ссылка                                                 |
| -------------------- | ------------------------------------------------------ |
| PGX                  | [Ссылка](https://github.com/jackc/pgx)                 |
| godotenv             | [Ссылка](https://github.com/joho/godotenv)             |
| goose (lib and tool) | [Ссылка](https:/github.com/pressly/goose)              |
| squirrel             | [Ссылка](https://github.com/Masterminds/squirrel)      |
| envconfig            | [Ссылка](https://github.com/kelseyhightower/envconfig) |
| gomock + mockgen     | [Ссылка](https://github.com/uber-go/mock)              |
| redis                | [Ссылка](https://github.com/redis/go-redis)            |
