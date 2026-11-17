# Урок 9. Проектирование API-контрактов и Swagger

[← все уроки](..)

Делал всё в заготовке с практики. На практике добавил swaggo-аннотации к GET /api/v1/status, сгенерировал спецификацию, подключил Swagger UI и сделал POST /api/v1/users. В домашке добавил ресурс задач с CRUD. Все пути начинаются с версии /api/v1, список задач отдаётся страницами через limit и offset, а ошибки на всех эндпоинтах приходят в одном формате с полями error и code. Это отдельный модуль, запускать из папки lesson09/usersapi.

## Запуск

```console
$ go run .
```

Swagger UI открывается на http://localhost:8080/swagger/index.html. Спецификация лежит в docs, после правки аннотаций её пересобирает swag init -g main.go --output ./docs.

| Метод | Путь | Успех | Ошибки |
| --- | --- | --- | --- |
| GET | /api/v1/status | 200 | |
| POST | /api/v1/users | 201 | 400 |
| GET | /api/v1/tasks | 200 | 400 |
| POST | /api/v1/tasks | 201 | 400 |
| GET | /api/v1/tasks/{id} | 200 | 400, 404 |
| PUT | /api/v1/tasks/{id} | 200 | 400, 404 |
| DELETE | /api/v1/tasks/{id} | 204 | 400, 404 |

```console
$ curl -s -X POST localhost:8080/api/v1/tasks -d '{"title":"Сдать ДЗ"}'
{"id":1,"title":"Сдать ДЗ","done":false}
$ curl -s -X POST localhost:8080/api/v1/tasks -d '{"title":""}'
{"error":"title required","code":"VALIDATION_ERROR"}
$ curl -s 'localhost:8080/api/v1/tasks?limit=1'
{"items":[{"id":1,"title":"Сдать ДЗ","done":false}],"limit":1,"offset":0,"total":1}
$ curl -s 'localhost:8080/api/v1/tasks?limit=1000'
{"error":"limit must be 1..100, offset >= 0","code":"VALIDATION_ERROR"}
$ curl -s -X PUT localhost:8080/api/v1/tasks/1 -d '{"title":"Сдать ДЗ","done":true}'
{"id":1,"title":"Сдать ДЗ","done":true}
$ curl -s -X DELETE localhost:8080/api/v1/tasks/1
$ curl -s localhost:8080/api/v1/tasks/1
{"error":"task not found","code":"NOT_FOUND"}
```

PUT заменяет задачу целиком, поэтому в теле и заголовок, и done. Список по умолчанию отдаёт 10 задач, limit можно от 1 до 100. Кривой JSON получает код INVALID_JSON, неверные поля и параметры VALIDATION_ERROR, а несуществующая задача NOT_FOUND.

## Тесты

```console
$ go test -cover .
ok  	lesson09-practice-stub	0.108s	coverage: 98.4% of statements
```

Одна таблица проходит по всем эндпоинтам и проверяет статус-коды, которые заявлены в аннотациях. Отдельно проверяю полный цикл задачи от создания до удаления, страницы списка, формат ошибки и то, что Swagger отдаёт doc.json.
