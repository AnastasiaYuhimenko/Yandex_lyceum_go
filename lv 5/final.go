package main

import (
	"slices"
)

type Player struct {
	Name    string
	Goals   int
	Misses  int
	Assists int
	Rating  float64
}

func (p *Player) calculateRating() {
	if p.Misses == 0 {
		p.Rating = float64(p.Goals) + float64(p.Assists)/2.0
	} else {
		p.Rating = float64(p.Goals+p.Assists/2) / float64(p.Misses)
	}
}

func NewPlayer(name string, goals, misses, assists int) *Player {
	pl := Player{Name: name, Goals: goals, Misses: misses, Assists: assists, Rating: 0}
	pl.calculateRating()
	return &pl
}

func goalsSort(players []Player) []Player {
	slices.SortFunc(players, func(a, b Player) int {
		if a.Goals != b.Goals {
			return b.Goals - a.Goals
		}
		switch {
		case a.Name < b.Name:
			return -1
		case a.Name > b.Name:
			return 1
		default:
			return 0
		}
	})
	return players
}

func ratingSort(players []Player) []Player {
	slices.SortFunc(players, func(a, b Player) int {
		if a.Rating != b.Rating {
			if a.Rating > b.Rating {
				return -1
			}
			return 1
		}
		switch {
		case a.Name < b.Name:
			return -1
		case a.Name > b.Name:
			return 1
		default:
			return 0
		}
	})
	return players
}

func gmSort(players []Player) []Player {
	slices.SortFunc(players, func(a, b Player) int {
		var ratioA, ratioB float64

		if a.Misses == 0 {
			ratioA = float64(a.Goals)
		} else {
			ratioA = float64(a.Goals) / float64(a.Misses)
		}

		if b.Misses == 0 {
			ratioB = float64(b.Goals)
		} else {
			ratioB = float64(b.Goals) / float64(b.Misses)
		}
		if ratioA != ratioB {
			if ratioA > ratioB {
				return -1
			}
			return 1
		}
		switch {
		case a.Name < b.Name:
			return -1
		case a.Name > b.Name:
			return 1
		default:
			return 0
		}
	})
	return players
}
