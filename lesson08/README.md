# Урок 8. HTTP-сервер на net/http

[← все уроки](..)

Сделал практику и домашку одним сервисом пользователей на chi. GET /health отвечает {"status":"ok"}, POST /users принимает имя и возраст, проверяет их и возвращает 201 с пользователем или 400 с описанием ошибки, а GET /users/{id} из домашки отдаёт сохранённого пользователя или 404. Пользователи хранятся в памяти. Это отдельный модуль, запускать из папки lesson08/usersapi.

## Запуск

```console
$ go run ./cmd/usersapi
$ curl -s localhost:8080/health
{"status":"ok"}
$ curl -s -X POST localhost:8080/users -d '{"name":"Alice","age":30}'
{"id":"usr-1","name":"Alice","age":30}
$ curl -s localhost:8080/users/usr-1
{"id":"usr-1","name":"Alice","age":30}
$ curl -s localhost:8080/users/usr-42
{"error":"user not found"}
$ curl -s -X POST localhost:8080/users -d '{"name":"","age":30}'
{"error":"name is required"}
```

Логи пишет log/slog в JSON, и пишут их все слои. Middleware логирует каждый запрос с request_id, методом, путём, статусом и временем, обработчик пишет предупреждение на неверный ввод, а хранилище сообщает, что пользователь сохранён.

```console
{"time":"2026-12-07T21:40:53.9888961+03:00","level":"INFO","msg":"user saved","user_id":"usr-1"}
{"time":"2026-12-07T21:40:53.9888961+03:00","level":"INFO","msg":"request","request_id":"DESKTOP/gGlcV83Cu0-000002","method":"POST","path":"/users","status":201,"duration_ms":0}
{"time":"2026-12-07T21:40:54.0585649+03:00","level":"WARN","msg":"invalid user","request_id":"DESKTOP/gGlcV83Cu0-000005","err":"name is required"}
{"time":"2026-12-07T21:40:54.0585649+03:00","level":"INFO","msg":"request","request_id":"DESKTOP/gGlcV83Cu0-000005","method":"POST","path":"/users","status":400,"duration_ms":0}
```

Ещё есть recovery, он ловит панику в обработчике, пишет её в лог и отвечает клиенту 500, так что сервер не падает из-за одного запроса. Таймауты чтения и записи у http.Server заданы явно.

## Тесты

```console
$ go test -cover ./...
ok  	usersapi	0.599s	coverage: 100.0% of statements
	usersapi/cmd/usersapi		coverage: 0.0% of statements
```

Через httptest проверяю /health, создание и чтение пользователя, все случаи 400 одной таблицей, 404 на неизвестный id и то, что recovery превращает панику в 500.
