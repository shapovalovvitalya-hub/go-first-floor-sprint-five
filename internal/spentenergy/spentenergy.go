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

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("You must specify a number of steps greater than 0") //необходимо указать количество шагов, большее 0
	}
	if weight <= 0 {
		return 0, errors.New("You must specify a weight greater than 0") //необходимо указать вес, больше 0
	}
	if height <= 0 {
		return 0, errors.New("You must specify a height greater than 0") //необходимо указать рост, больше 0
	}
	if duration <= 0 {
		return 0, errors.New("You must specify a duration greater than 0") //необходимо указать продолжительность тренировки, большую 0
	}
	// Рассчитываем среднюю скорость
	speed := MeanSpeed(steps, height, duration)
	// Переводим продолжительность в минуты
	durationInMinutes := duration.Minutes()
	// Рассчитываем потраченные калории
	calories := (weight * speed * durationInMinutes * walkingCaloriesCoefficient) / minInH
	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("You must specify a number of steps greater than 0") //необходимо указать количество шагов, большее 0
	}
	if weight <= 0 {
		return 0, errors.New("You must specify a weight greater than 0") //необходимо указать вес, больше 0
	}
	if height <= 0 {
		return 0, errors.New("You must specify a height greater than 0") //необходимо указать рост, больше 0
	}
	if duration <= 0 {
		return 0, errors.New("You must specify a duration greater than 0") //необходимо указать продолжительность тренировки, большую 0
	}

	// Рассчитываем среднюю скорость
	speed := MeanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationInMinutes := duration.Minutes()

	// Рассчитываем потраченные калории
	calories := (weight * speed * durationInMinutes) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
	return 0
}
	hours := duration.Hours() // конвертируем продолжительность в часы
	dist := Distance(steps, height) // рассчитываем среднюю скорость, деля расстояние на время
	return dist / hours 
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	// рассчитываем длину шага на основе роста и коэффициента
	stepLength := height * stepLengthCoefficient 
	// рассчитываем расстояние в километрах, умножая длину шага на количество шагов и деля на количество метров в километре
	return (stepLength * float64(steps)) / float64(mInKm) 
}
	