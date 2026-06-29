package main

import (
	"fmt"
	"strconv"
)

const defaultDailyRateCents = 10000

var dailyRateCentsByCategory = map[int]int{
	1: 11000, // SUV: Lexus RX
	2: 8000,  // Sedans: Corolla, Civic, 3 Series, A4, E-Class, Sonata, Altima
	4: 11500, // Trucks: F-150, Silverado
}

var allowedRentalDays = []int{1, 3, 7, 14, 30}

func buildCarPageData(car Model, requestedDays string) carPageData {
	days := validRentalDays(requestedDays)

	periods := make([]RentalPeriod, 0, len(allowedRentalDays))
	for _, periodDays := range allowedRentalDays {
		periods = append(periods, RentalPeriod{
			Days:     periodDays,
			Label:    rentalPeriodLabel(periodDays),
			Selected: periodDays == days,
		})
	}

	return carPageData{
		Car:            car,
		Days:           days,
		RentalPeriods:  periods,
		EstimatedTotal: rentalEstimate(car, days),
	}
}

func rentalEstimate(car Model, days int) string {
	dailyRate := dailyRateCentsByCategory[car.CategoryId]
	if dailyRate == 0 {
		dailyRate = defaultDailyRateCents
	}

	return formatCents(dailyRate * days)
}

func rentalPeriodLabel(days int) string {
	if days == 1 {
		return "1 day"
	}

	return fmt.Sprintf("%d days", days)
}

func validRentalDays(value string) int {
	days, err := strconv.Atoi(value)
	if err != nil {
		return allowedRentalDays[0]
	}

	for _, allowedDays := range allowedRentalDays {
		if days == allowedDays {
			return days
		}
	}

	return allowedRentalDays[0]
}

func formatCents(cents int) string {
	return fmt.Sprintf("EUR %d.%02d", cents/100, cents%100)
}
