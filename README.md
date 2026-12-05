# Разработка на Go

[![test](https://github.com/masesmirnov/x5-go-course/actions/workflows/test.yml/badge.svg)](https://github.com/masesmirnov/x5-go-course/actions/workflows/test.yml)
[![go](https://img.shields.io/github/go-mod/go-version/masesmirnov/x5-go-course)](go.mod)
[![demo](https://img.shields.io/badge/demo-live-2ea44f)](https://polka.maserov.com)

Мои домашки по курсу X5 Tech в ВШЭ, осень 2026.

| Урок | Тема | Задачи |
| --- | --- | --- |
| 2 | [Типы данных, управляющие конструкции и функции](lesson02) | FizzBuzz, статистика по суммам, категория заказа |
| 3 | [Функции, указатели, структуры, слайсы и мапы](lesson03) | Заказ с позициями, суммой и статусами |
| 4 | [Интерфейсы](lesson04) | Диспетчер уведомлений с email и push |
| 5 | [Обработка ошибок](lesson05) | Понятные ошибки и защита от паники в диспетчере |
| 6 | [Пакеты, модули и архитектура сервиса](lesson06) | Утилита уведомлений по слоям |
| 8 | [HTTP-сервер на net/http](lesson08) | Сервис пользователей на chi с логами |
| 9 | [Проектирование API-контрактов и Swagger](lesson09) | CRUD задач с пагинацией и Swagger |
| 10 | [Текущий контроль](https://github.com/masesmirnov/x5-go-course/tree/control/project) | Сервис заказов |
| 14 | [Данные и персистентность](lesson14) | Пользователи и задачи в PostgreSQL |
| | [Итоговый проект](project) | Магазин «Полка» |

| Бонус | Задание |
| --- | --- |
| Тема 2 | [СР-1, аналитика продаж](bonus/sales-analytics) |
| Тема 5 | [СР-2, стоимость доставки](bonus/delivery) |
| Тема 9 | [СЗ №3, конкурентный обработчик](bonus/concurrency) |

Контрольная и итоговый проект это один проект в папке project. На контрольной, это тег [control](https://github.com/masesmirnov/x5-go-course/tree/control/project), был один сервис заказов, который создаёт заказ, меняет статус и показывает историю. К итоговому проекту он вырос в магазин с каталогом и остатками, корзиной, оформлением с доставкой и консолью оператора, это четыре сервиса за общим шлюзом.

Каждый пуш GitHub сам прогоняет через gofmt, golangci-lint и тесты на Linux, macOS и Windows. Бонус с горутинами ещё проверяется через -race, а урок 14 гоняется против настоящего PostgreSQL. Вывод программ из корневого модуля видно прямо в прогоне. Уроки со 2-го по 5-й запускаются из корня:

```sh
git clone https://github.com/masesmirnov/x5-go-course
cd x5-go-course
go test ./...
```

Начиная с 6-го урока, бонусы и проект лежат отдельными модулями, их тесты запускаются из своих папок.
