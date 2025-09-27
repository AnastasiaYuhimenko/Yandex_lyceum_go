package main

import (
	"math/rand"
	"time"
)

type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

type Report struct {
	User
	ReportID int
	Date     string
}

func CreateReport(user User, reportDate string) Report {
	reportID := rand.Int()
	return Report{
		User: User{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Age:   user.Age,
		},
		ReportID: reportID,
		Date:     reportDate,
	}
}

func GenerateUserReports(users []User, reportDate string) []Report {
	res := make([]Report, 0)
	for _, user := range users {
		rep := CreateReport(user, reportDate)
		res = append(res, rep)
	}
	return res
}

func main() {
	rand.Seed(time.Now().UnixNano())
}
