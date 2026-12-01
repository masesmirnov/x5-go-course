# Урок 14. Данные и персистентность

[← все уроки](..)

Взял заготовку с практики, API на chi с пользователями в памяти, и перевёл хранилище на PostgreSQL, не меняя ответы API. В домашке добавил задачи с полным CRUD, у каждой задачи есть владелец из users, и обновил Swagger. Это отдельный модуль, запускать из папки lesson14/usersapi.

## Миграции

Схему описывают три goose-миграции в migrations. Первая создаёт users с уникальным email и индексом по created_at, вторая добавляет status со значением active по умолчанию, третья создаёт tasks с внешним ключом user_id на users. У каждой есть down, так что любую можно откатить.

## Запуск

```console
$ docker compose up -d
$ export DATABASE_URL='postgres://postgres:postgres@localhost:5432/lesson14?sslmode=disable'
$ goose -dir migrations postgres "$DATABASE_URL" up
$ go run .
```

Подключаюсь через sqlx с драйвером pgx. У пула явно заданы MaxOpenConns, MaxIdleConns и время жизни соединения, а при старте сервис делает Ping с таймаутом. Swagger UI открывается на http://localhost:8080/swagger/index.html.

```console
$ curl -s -X POST localhost:8080/users -d '{"email":"alice@campus.local","name":"Alice"}'
{"id":1,"email":"alice@campus.local","name":"Alice","status":"active","created_at":"2026-12-07T21:41:31.099335+03:00"}
$ curl -s -X POST localhost:8080/users -d '{"email":"alice@campus.local","name":"Alice"}'
{"error":"email already taken"}
$ curl -s -X POST localhost:8080/tasks -d '{"user_id":1,"title":"Сдать ДЗ"}'
{"id":1,"user_id":1,"title":"Сдать ДЗ","done":false,"created_at":"2026-12-07T21:41:31.143206+03:00"}
$ curl -s -X POST localhost:8080/tasks -d '{"user_id":42,"title":"Сдать ДЗ"}'
{"error":"user not found"}
$ curl -s -X PUT localhost:8080/tasks/1 -d '{"title":"Сдать ДЗ","done":true}'
{"id":1,"user_id":1,"title":"Сдать ДЗ","done":true,"created_at":"2026-12-07T21:41:31.143206+03:00"}
$ curl -s -X DELETE localhost:8080/tasks/1
$ curl -s localhost:8080/tasks/1
{"error":"task not found"}
```

Пользователь создаётся в транзакции. BeginTxx, проверка email через SELECT EXISTS, INSERT и Commit, а defer с Rollback откатывает всё, если что-то пошло не так. UNIQUE на email остаётся страховкой на случай, если две транзакции проверят один email одновременно, поэтому код 23505 сервис тоже превращает в 409. Задача создаётся так же, в транзакции проверяю, что владелец существует, а гонку ловит внешний ключ с кодом 23503. Несуществующий id отличается от сбоя базы, на sql.ErrNoRows сервис отвечает 404, на всё остальное 500.

## Тесты

Тесты обработчиков идут через httptest поверх настоящего хранилища. Без базы они пропускаются, а в GitHub Actions для них поднимается Postgres, накатываются миграции, и тесты проходят по-настоящему.

```console
$ go test -cover .
ok  	usersapi	0.260s	coverage: 81.2% of statements
```

Проверяю создание и чтение пользователя, 409 на повторный email, полный цикл задачи от создания до удаления и все ошибки задач одной таблицей, включая задачу для несуществующего пользователя.
