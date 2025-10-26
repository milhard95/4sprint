package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {

	values := strings.Split(data, ",")

	if len(values) != 2 {
		return 0, 0, fmt.Errorf("Должно быть 2 значения через запятую")
	}

	steps, err := strconv.Atoi(values[0])
	if err != nil {
		return 0, 0, err
	}

	if steps <= 0 {
		return 0, 0, fmt.Errorf("Количество шагов не может быть меньше или равно нулю")
	}

	duration, err := time.ParseDuration(values[1])
	if err != nil {
		return 0, 0, err
	}

	if duration <= 0 {
		return 0, 0, fmt.Errorf("Время тренировки не может быть меньше или равно нулю")
	}

	return steps, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps == 0 {
		return ""
	}

	length := float64(steps) * stepLength / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\n", steps) +
		fmt.Sprintf("Дистанция составила %.2f км.\n", length) +
		fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)

	return result
}
