package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// method parse string format: "678,0h50m" to struct DaySteps
func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию

	parts := strings.Split(datastring, ",")

	// checking for incorrect data entry
	if len(parts) != 2 {
		return fmt.Errorf("")
	}

	// checking for the int data type
	ds.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("incorrect data type: expected int")
	}

	// checking for a negative number of steps
	if ds.Steps < 0 {
		return fmt.Errorf("incorrect numbers of steps: %d, the number of steps must be at least zero", ds.Steps)
	}

	// checking for the time.Duration data type
	ds.Duration, err = time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("incorrect data type: expected time.Duration")
	}

	// checking that the duration is greater than zero
	if ds.Duration <= 0 {
		return fmt.Errorf("incorrect duration: %v, the duration must be greater than zero", ds.Duration)
	}

	return nil
}

// method
func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию

	var calories float64
	var err error

	dist := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err = spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	str := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories)

	return str, nil
}
