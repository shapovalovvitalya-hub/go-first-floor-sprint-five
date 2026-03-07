package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps                 int           //количество шагов, проделанных за тренировку.
	TrainingType          string        // тип тренировки(бег или ходьба).
	Duration              time.Duration // длительность тренировки.
	personaldata.Personal               // встроенная структура Personal из пакета personaldata, у которой есть метод Print().
}

// метод Parse, который принимает строку с данными о тренировке, парсит ее и заполняет поля структуры Training. Строка будет в формате: "количество шагов,тип тренировки,длительность". Например: "10000,Ходьба,1h30m".
func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	data := strings.Split(datastring, ",")

	if len(data) != 3 {
		return fmt.Errorf("invalid input format") // проверяем, что строка содержит ровно 3 части, разделенные запятыми
	}
	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("invalid steps") // проверяем, что количество шагов положительное число
	}
	duration, err := time.ParseDuration(data[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return fmt.Errorf("invalid duration") // проверяем, что длительность положительное число
	}
	t.Steps = steps
	t.TrainingType = data[1]
	t.Duration = duration

	return nil
}

// метод ActionInfo, который возвращает строку с информацией о тренировке, включая тип тренировки, длительность, дистанцию, скорость и количество сожженных калорий.
func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(
			t.Steps,
			t.Weight,
			t.Height,
			t.Duration,
		)

	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(
			t.Steps,
			t.Weight,
			t.Height,
			t.Duration,
		)

	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories,
	)

	return result, nil
}
