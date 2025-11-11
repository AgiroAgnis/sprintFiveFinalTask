package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// func calculates how mane calories has spent while walking
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	// checking for a negative number of steps
	if steps <= 0 {
		return 0, fmt.Errorf("incorrect numbers of steps: %d, the number of steps must be greater then zero", steps)
	}

	// checking for the correct weight
	// (the weight of a healthy adult cannot be less than 35 or more than 150)
	if weight < 35.0 || weight > 150.0 {
		return 0, fmt.Errorf("incorrect weight: %.2f, should be in the range [35.0, 150.0]", weight)
	}

	// checking for the correct height
	// (the height of a healthy adult cannot be less than 140 or more than 250)
	if height < 1.40 || height > 2.50 {
		return 0, fmt.Errorf("incorrect height: %.2f, should be in the range [1.40, 2.50]", height)
	}

	// checking that the duration is greater than zero
	if duration <= 0 {
		return 0, fmt.Errorf("incorrect duration: %v, the duration must be greater than zero", duration)
	}

	// calculating the mean speed
	mSpeed := MeanSpeed(steps, height, duration)

	// calculating calories while walking
	durationInMinutes := duration.Minutes()
	calories := (weight * mSpeed * durationInMinutes) / minInH
	caloriesWhileWalking := calories * walkingCaloriesCoefficient

	return caloriesWhileWalking, nil
}

// func calculates how mane calories has spent while runnig
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	// checking for a negative number of steps
	if steps <= 0 {
		return 0, fmt.Errorf("incorrect numbers of steps: %d, the number of steps must be greater then zero", steps)
	}

	// checking for the correct weight
	// (the weight of a healthy adult cannot be less than 35 or more than 150)
	if weight < 35.0 || weight > 150.0 {
		return 0, fmt.Errorf("incorrect weight: %.2f, should be in the range [35.0, 150.0]", weight)
	}

	// checking for the correct height
	// (the height of a healthy adult cannot be less than 140 or more than 250)
	if height < 1.40 || height > 2.50 {
		return 0, fmt.Errorf("incorrect height: %.2f, should be in the range [1.40, 2.50]", height)
	}

	// checking that the duration is greater than zero
	if duration <= 0 {
		return 0, fmt.Errorf("incorrect duration: %v, the duration must be greater than zero", duration)
	}

	// calculating the mean speed
	mSpeed := MeanSpeed(steps, height, duration)

	// calculating calories
	durationInMinutes := duration.Minutes()
	calories := (weight * mSpeed * durationInMinutes) / minInH

	return calories, nil
}

// func calculates the mean speed
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию

	// checking for a negative number of steps
	if steps <= 0 {
		return 0
	}

	// checking that the duration is greater than zero
	if duration <= 0 {
		return 0
	}

	// calculating the mean speed
	dist := Distance(steps, height)
	durationInHours := duration.Hours()
	mSpeed := dist / durationInHours

	return mSpeed
}

// func calculates the distance
func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию

	stepLength := stepLengthCoefficient * height
	dist := (stepLength * float64(steps)) / mInKm
	return dist
}
