# go-musthave-shortener-tpl

Шаблон репозитория для трека «Сервис сокращения URL».

## Начало работы

1. Склонируйте репозиторий в любую подходящую директорию на вашем компьютере.
2. В корне репозитория выполните команду `go mod init <name>` (где `<name>` — адрес вашего репозитория на GitHub без префикса `https://`) для создания модуля.

## Обновление шаблона

Чтобы иметь возможность получать обновления автотестов и других частей шаблона, выполните команду:

```
git remote add -m v2 template https://github.com/Yandex-Practicum/go-musthave-shortener-tpl.git
```

Для обновления кода автотестов выполните команду:

```
git fetch template && git checkout template/v2 .github
```

Затем добавьте полученные изменения в свой репозиторий.

## Запуск автотестов

Для успешного запуска автотестов называйте ветки `iter<number>`, где `<number>` — порядковый номер инкремента. Например, в ветке с названием `iter4` запустятся автотесты для инкрементов с первого по четвёртый.

При мёрже ветки с инкрементом в основную ветку `main` будут запускаться все автотесты.

Подробнее про локальный и автоматический запуск читайте в [README автотестов](https://github.com/Yandex-Practicum/go-autotests).

## Структура проекта

Приведённая в этом репозитории структура проекта является рекомендуемой, но не обязательной.

Это лишь пример организации кода, который поможет вам в реализации сервиса.

При необходимости можно вносить изменения в структуру проекта, использовать любые библиотеки и предпочитаемые структурные паттерны организации кода приложения, например:
- **DDD** (Domain-Driven Design)
- **Clean Architecture**
- **Hexagonal Architecture**
- **Layered Architecture**

Покрытие тестами проекта:
go test -cover ./...


Смена репозитория:
- как было: git remote add -m v2 template https://github.com/Yandex-Practicum/go-musthave-shortener-tpl.git
- как должно стать git remote add -m v2 template https://practicum.gitlab.yandexcloud.net/Yandex-Practicum/go-musthave-shortener-tpl.git
- команда для смены репозитория шаблона: git remote set-url template https://practicum.gitlab.yandexcloud.net/Yandex-Practicum/go-musthave-shortener-tpl.git

Было:
origin	https://github.com/rakot9/ya-practicum-shortener-url.git (fetch)
origin	https://github.com/rakot9/ya-practicum-shortener-url.git (push)
template	https://practicum.gitlab.yandexcloud.net/Yandex-Practicum/go-musthave-shortener-tpl.git (fetch)
template	https://practicum.gitlab.yandexcloud.net/Yandex-Practicum/go-musthave-shortener-tpl.git (push)

Выполним команду:


Накатывание/откат миграций
migrate create -ext sql -dir ./migrations -seq create_shortener_table
migrate -database "postgres://velobos:test@127.0.0.1:5432/velobos?sslmode=disable"  -path ./migrations up
migrate -database "postgres://velobos:test@127.0.0.1:5432/velobos?sslmode=disable"  -path ./migrations down
migrate -database "postgres://velobos:test@127.0.0.1:5432/velobos?sslmode=disable"  -path ./migrations force 1

Запуск приложения с файловым хранилищем:
go run . -f "test.txt"

Запуск приложения с БД:
go run . -d "postgres://velobos:test@127.0.0.1:5432/velobos?sslmode=disable"

echo "COOKIE_SECRET=$(openssl rand -base64 32)" >> .env

Запуск тестов:
2 shortenertest -test.v -test.run=^TestIteration2$ -binary-path=cmd/shortener/shortener -source-path=.
8  shortenertest -test.v -test.run=^TestIteration8$ -binary-path=cmd/shortener/shortener -source-path=. -server-port=8080 -file-storage-path=storage.txt
9  shortenertest -test.v -test.run=^TestIteration9$ -binary-path=cmd/shortener/shortener -source-path=. -server-port=8080 -file-storage-path=storage.txt
10 shortenertest -test.v -test.run=^TestIteration10$ -binary-path=cmd/shortener/shortener -source-path=. -server-port=8080 -file-storage-path=storage.txt -database-dsn "postgres://velobos:test@127.0.0.1:5432/velobos?sslmode=disable"

11 shortenertest -test.v -test.run=^TestIteration11$ -binary-path=cmd/shortener/shortener -server-port=8080 -database-dsn "postgres://velobos:test@127.0.0.1:5432/velobos?sslmode=disable"

12 shortenertest -test.v -test.run=^TestIteration12$ -binary-path=cmd/shortener/shortener -server-port=8080 -database-dsn "postgres://velobos:test@127.0.0.1:5432/velobos?sslmode=disable"

13 shortenertest -test.v -test.run=^TestIteration13$ -binary-path=cmd/shortener/shortener -server-port=8080 -database-dsn "postgres://velobos:test@127.0.0.1:5432/velobos?sslmode=disable"

14 shortenertest -test.v -test.run=^TestIteration14$ -binary-path=cmd/shortener/shortener -database-dsn "postgres://velobos:test@127.0.0.1:5432/velobos?sslmode=disable"

15 shortenertest -test.v -test.run=^TestIteration15$ -binary-path=cmd/shortener/shortener -database-dsn "postgres://velobos:test@127.0.0.1:5432/velobos?sslmode=disable"