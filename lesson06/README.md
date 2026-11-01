# Урок 6. Пакеты, модули и архитектура сервиса

[← все уроки](..)

Разложил утилиту уведомлений по пакетам, как в задании для практики. Это отдельный модуль со своим go.mod, main лежит в cmd/notifier, а handler, service, repository, notifier, model и config в internal. Запускать из папки lesson06/notifier.

## Запуск

```console
$ go run ./cmd/notifier
email to student@example.com: Заказ готов
push to device-42: Заказ готов
отправлено уведомление: {ID:1 Message:Заказ готов}
```

Запрос проходит сверху вниз. handler принимает сообщение, service проверяет его, рассылает по каналам и отдаёт repository на сохранение, а repository хранит уведомления в памяти. Интерфейс Repository лежит в service, рядом с тем, кому он нужен, и в нём только Save. Саму реализацию сервис получает через конструктор New, а собирает всё вместе main.

Адрес почты и id устройства читаются из переменных окружения NOTIFY_EMAIL и NOTIFY_DEVICE_ID, а если их нет, берутся значения по умолчанию. Например, NOTIFY_EMAIL=dean@example.com go run ./cmd/notifier отправит письмо на другой адрес.

## Сборка и тесты

```console
$ go build ./... && go vet ./...
$ go test -cover ./...
	example.com/notifier/cmd/notifier		coverage: 0.0% of statements
ok  	example.com/notifier/internal/config	0.417s	coverage: 100.0% of statements
	example.com/notifier/internal/handler		coverage: 0.0% of statements
?   	example.com/notifier/internal/model	[no test files]
ok  	example.com/notifier/internal/notifier	0.414s	coverage: 94.1% of statements
ok  	example.com/notifier/internal/repository	0.413s	coverage: 100.0% of statements
ok  	example.com/notifier/internal/service	0.422s	coverage: 94.7% of statements
```

Сервис в тестах получает хранилище в памяти и заглушки вместо каналов, в том числе канал, который паникует, так что видно, сохранилось ли уведомление и что вернулось при сбое. Конфиг проверяю через t.Setenv.
