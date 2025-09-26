package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

var (
	ErrStepsIncorrect    = errors.New("ошибка некорректное число шагов")
	ErrDurationIncorrect = errors.New("ошибка некорректная продолжительность")
	ErrWeightIncorrect   = errors.New("ошибка некорректный вес")
	ErrHeightIncorrect   = errors.New("ошибка некорректный рост")
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, ErrStepsIncorrect
	}
	if weight <= 0 {
		return 0, ErrWeightIncorrect
	}
	if height <= 0 {
		return 0, ErrHeightIncorrect
	}
	if duration <= 0 {
		return 0, ErrDurationIncorrect
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	calories := ((weight * meanSpeed * duration.Minutes()) / minInH) * walkingCaloriesCoefficient // Число затраченных калорий с учетом коэф.
	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, ErrStepsIncorrect
	}
	if weight <= 0 {
		return 0, ErrWeightIncorrect
	}
	if height <= 0 {
		return 0, ErrHeightIncorrect
	}
	if duration <= 0 {
		return 0, ErrDurationIncorrect
	}
	speed := MeanSpeed(steps, height, duration)
	calories := (weight * speed * duration.Minutes()) / minInH // Число затраченных калорий
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	meanSpeed := distance / duration.Hours()
	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	dist := stepLen * float64(steps) / mInKm
	return dist
}
