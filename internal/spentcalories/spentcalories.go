package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {

	values := strings.Split(data, ",")

	if len(values) != 3 {
		return 0, "", 0, fmt.Errorf("Некорректные данные для анализа")
	}

	if values[1] == "" {
		return 0, "", 0, fmt.Errorf("Не заполнен вид активности")
	}

	steps, err := strconv.Atoi(values[0])
	if err != nil {
		return 0, "", 0, err
	}

	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("Количество шагов не может быть меньше или равно нулю")
	}

	duration, err := time.ParseDuration(values[2])
	if err != nil {
		return 0, "", 0, err
	}

	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("Время тренировки не может быть меньше или равно нулю")
	}

	return steps, values[1], duration, nil

}

func distance(steps int, height float64) float64 {
	return float64(steps) * height * stepLengthCoefficient / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration == 0 {
		return 0
	}

	result := distance(steps, height) / duration.Hours()

	if result < 0 {
		result = 0
	}

	return result
}

func TrainingInfo(data string, weight, height float64) (string, error) {

	steps, active, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var calories float64

	switch active {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)

	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Тип тренировки: %s\n", active) +
		fmt.Sprintf("Длительность: %.2f ч.\n", duration.Hours()) +
		fmt.Sprintf("Дистанция: %.2f км.\n", distance(steps, height)) +
		fmt.Sprintf("Скорость: %.2f км/ч\n", meanSpeed(steps, height, duration)) +
		fmt.Sprintf("Сожгли калорий: %.2f\n", calories)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("Количество шагов не может быть меньше или равно нуля")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("Время не может быть меньше или равно нуля")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("Вес не может быть меньше или равно нуля")
	}

	if height <= 0 {
		return 0, fmt.Errorf("Рост не может быть меньше или равно нуля")
	}

	meanSpeed := meanSpeed(steps, height, duration)

	result := (weight * meanSpeed * duration.Minutes()) / minInH

	if result < 0 {
		return 0, fmt.Errorf("Количество калорий не может быть меньше нуля")
	}

	return result, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	RunningSpentCalories, err := RunningSpentCalories(steps, weight, height, duration)

	if err != nil {
		return 0, err
	}

	return RunningSpentCalories * walkingCaloriesCoefficient, nil
}
