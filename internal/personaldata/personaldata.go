package personaldata

import "fmt"

// the structure stores user data
type Personal struct {
	// TODO: добавить поля
	Name   string
	Weight float64
	Height float64
}

// method print inforamaation about user
func (p Personal) Print() {
	// TODO: реализовать функцию
	fmt.Printf("Имя: %s\nВес: %.2f кг.\nРост: %.2f м.\n", p.Name, p.Weight, p.Height)
}
