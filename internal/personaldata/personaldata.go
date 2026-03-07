package personaldata

import "fmt"

// структура Personal, которая будет хранить личные данные пользователя
type Personal struct {
	// TODO: добавить поля
	Name   string  //имя пользователя;
	Weight float64 // вес пользователя;
	Height float64 // рост пользователя.
}

// вывести на экран информацию о пользователе в формате:
// Имя: <имя пользователя>
// Вес: <вес пользователя> кг.
// Рост: <рост пользователя> м.
func (p Personal) Print() {
	// TODO: реализовать функцию
	fmt.Printf(
		"Имя: %s\nВес: %.2f кг.\nРост: %.2f м.\n",
		p.Name,
		p.Weight,
		p.Height,
	)
}
