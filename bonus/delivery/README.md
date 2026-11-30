# Starter СР-2

Реализуйте TODO в пакетах `service` и `repository`. Публичные имена и сигнатуры
менять нельзя: их использует преподавательский набор тестов.

```bash
go test ./...
go test -cover ./...
gofmt -w .
```

Перед сдачей опишите в этом README направление зависимостей между пакетами и
приведите итоговый процент покрытия бизнес-логики.

## Зависимости между пакетами

```text
repository → service → model
```

model ни от кого не зависит. service зависит только от model и сам объявляет интерфейс TariffRepository, который ему нужен. repository зависит от service, потому что хранит реализации DeliveryPricer и возвращает ErrUnknownTariff. Про repository service ничего не знает, калькулятор получает хранилище снаружи через NewCalculator.

## Покрытие

```console
$ go test -cover ./...
?   	example.com/delivery/model	[no test files]
	example.com/delivery/repository		coverage: 0.0% of statements
ok  	example.com/delivery/service	0.396s	coverage: 97.2% of statements
```

Бизнес-логика в service покрыта на 97.2%. Хранилище отдельно не тестирую, его вызывают тесты калькулятора.
