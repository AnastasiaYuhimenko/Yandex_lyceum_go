package main

import (
	"errors"
	"fmt"
	"slices"
)

type CompanyInterface interface {
	AddWorkerInfo(name, position string, salary, experience uint) error
	SortWorkers() ([]string, error)
}

type Worker struct {
	Name       string
	Position   string
	Salary     uint
	Experience uint
}

type Company struct {
	workers []Worker
}

func (c *Company) AddWorkerInfo(name, position string, salary, experience uint) error {
	if (position != "директор") && (position != "зам. директора") && position != "начальник цеха" && position != "мастер" && position != "рабочий" {
		return errors.New("Не валидный тип работы")
	}
	c.workers = append(c.workers, Worker{Name: name, Position: position, Salary: salary, Experience: experience})
	return nil
}

func findIndex(slice []string, value string) int {
	for i, v := range slice {
		if v == value {
			return i
		}
	}
	return -1
}

func (c *Company) SortWorkers() ([]string, error) {

	slices.SortFunc(c.workers, func(a, b Worker) int {
		pos := []string{"директор", "зам. директора", "начальник цеха", "мастер", "рабочий"}
		switch {
		case a.Salary*a.Experience < b.Salary*b.Experience:
			return 1
		case a.Salary*a.Experience > b.Salary*b.Experience:
			return -1
		default:
			switch {
			case findIndex(pos, a.Position) < findIndex(pos, b.Position):
				return -1
			case findIndex(pos, a.Position) > findIndex(pos, b.Position):
				return 1
			default:
				return 0
			}
		}
	})

	res := make([]string, 0)
	for _, el := range c.workers {
		r := fmt.Sprintf("%s — %d — %s", el.Name, el.Salary*el.Experience, el.Position)
		res = append(res, r)
	}
	return res, nil
}
