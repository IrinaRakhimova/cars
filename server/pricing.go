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
	dailyRate := dailyRateCentsByCategory[car.CategoryId]
	if dailyRate == 0 {
		dailyRate = defaultDailyRateCents
	}

	periods := make([]RentalPeriod, 0, len(allowedRentalDays))
	for _, periodDays := range allowedRentalDays {
		label := fmt.Sprintf("%d days", periodDays)
		if periodDays == 1 {
			label = "1 day"
		}

		periods = append(periods, RentalPeriod{
			Days:     periodDays,
			Label:    label,
			Selected: periodDays == days,
		})
	}

	return carPageData{
		Model:          car,
		RentalPeriods:  periods,
		EstimatedTotal: formatCents(dailyRate * days),
	}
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
