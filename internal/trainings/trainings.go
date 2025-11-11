package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// struct with inframation about training
type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// method that parse input inforamation
func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию

	parts := strings.Split(datastring, ",")

	// checking for incorrect data entry
	if len(parts) != 3 {
		return fmt.Errorf("incorrect data entry")
	}

	// checking for the int data type
	t.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("incorrect data type: expected int")
	}

	// checking for a negative number of steps
	if t.Steps <= 0 {
		return fmt.Errorf("incorrect numbers of steps: %d, the number of steps must be greater then zero", t.Steps)
	}

	t.TrainingType = parts[1]

	// checking for the time.Duration data type
	t.Duration, err = time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("incorrect data type: expected time.Duration")
	}

	// checking that the duration is greater than zero
	if t.Duration <= 0 {
		return fmt.Errorf("incorrect duration: %v, the duration must be greater than zero", t.Duration)
	}

	return nil
}

// method that print inforamation about user
func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию

	dist := spentenergy.Distance(t.Steps, t.Height)

	mSpeed := spentenergy.MeanSpeed(t.Steps, t.Weight, t.Duration)

	var calories float64
	var err error

	// chosing right training type
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	// checkin for error
	if err != nil {
		return "", err
	}

	// formating result string
	str := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, mSpeed, calories)
	return str, nil
}
