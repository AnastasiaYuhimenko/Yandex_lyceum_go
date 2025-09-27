package main

import (
	"fmt"
	"math"
	"time"
)

func main() {
	var timeS string
	var name string
	var lastName string
	var secondName string
	var first float64
	var second float64
	var third float64

	fmt.Scanln(&timeS)
	fmt.Scanln(&name)
	fmt.Scanln(&lastName)
	fmt.Scanln(&secondName)

	fmt.Scanln(&first)
	fmt.Scanln(&second)
	fmt.Scanln(&third)

	parsed_date, err := time.Parse("02.01.2006", timeS)
	if err != nil {
		fmt.Print(err)
	}

	parsed_date = parsed_date.AddDate(0, 0, 15)
	total := first + second + third
	total_rub := int(total)
	total_cop := int(math.Round((total - float64(total_rub)) * 100))

	if total_cop < 0 {
		total_cop = 0
	}

	if total_cop >= 100 {
		total_rub += total_cop / 100
		total_cop = total_cop % 100
	}

	message := fmt.Sprintf("Уважаемый, %s %s %s, доводим до вашего сведения, что бухгалтерия сформировала документы по факту выполненной вами работы.\n"+
		"Дата подписания договора: %s. Просим вас подойти в офис в любое удобное для вас время в этот день.\n"+
		"Общая сумма выплат составит %d руб. %d коп.\n\n"+
		"С уважением,\n"+
		"Гл. бух. Иванов А.Е.", lastName, name, secondName, parsed_date.Format("02.01.2006"), total_rub, total_cop)

	fmt.Println(message)
}
