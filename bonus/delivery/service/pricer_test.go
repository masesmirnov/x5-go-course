package service_test

import (
	"errors"
	"testing"

	"example.com/delivery/model"
	"example.com/delivery/repository"
	"example.com/delivery/service"
)

func TestPrice(t *testing.T) {
	cases := []struct {
		name        string
		pricer      service.DeliveryPricer
		weightGrams int
		distanceKM  int
		want        int64
	}{
		{"courier_one_kg", service.NewCourier(), 1_000, 10, 40_000},
		{"courier_rounds_up", service.NewCourier(), 1_001, 10, 45_000},
		{"pickup", service.NewPickup(), 500, 4, 14_000},
		{"express_max_distance", service.NewExpress(), 3_000, 300, 980_000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.pricer.Price(tc.weightGrams, tc.distanceKM)
			if err != nil {
				t.Fatalf("Price() error = %v", err)
			}
			if got != tc.want {
				t.Fatalf("Price() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestPriceErrors(t *testing.T) {
	cases := []struct {
		name        string
		pricer      service.DeliveryPricer
		weightGrams int
		distanceKM  int
		want        error
	}{
		{"zero_weight", service.NewPickup(), 0, 5, service.ErrInvalidWeight},
		{"negative_weight", service.NewExpress(), -1, 5, service.ErrInvalidWeight},
		{"zero_distance", service.NewCourier(), 1_000, 0, service.ErrInvalidDistance},
		{"too_far", service.NewPickup(), 1_000, 51, service.ErrDistanceTooLarge},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.pricer.Price(tc.weightGrams, tc.distanceKM)
			if !errors.Is(err, tc.want) {
				t.Fatalf("errors.Is(%v, %v) = false", err, tc.want)
			}
		})
	}
}

func TestCalculatorPriceError(t *testing.T) {
	calculator := service.NewCalculator(repository.Default())
	_, err := calculator.Calculate(model.Order{ID: "order-3", Tariff: "pickup", WeightGrams: 1_000, DistanceKM: 80})

	if !errors.Is(err, service.ErrDistanceTooLarge) {
		t.Fatalf("errors.Is(%v, ErrDistanceTooLarge) = false", err)
	}
	var priceErr *service.OrderPriceError
	if !errors.As(err, &priceErr) {
		t.Fatalf("errors.As(%v, *OrderPriceError) = false", err)
	}
	if priceErr.OrderID != "order-3" || priceErr.Tariff != "pickup" {
		t.Fatalf("unexpected error: %+v", priceErr)
	}
}
