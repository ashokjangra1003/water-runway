package main

import (
	"fmt"
)

type Outcome struct {
	Day   int `json:"day"`
	Short int `json:"short"`
	Left  int `json:"left"`
}

type Input struct {
	Capacity int     `json:"capacity"`
	Initial  int     `json:"initial"`
	Days     [][]int `json:"days"`
}

// Runway simulates a cooling-water tank with daily delivery limits and overflow.
func Runway(in Input) (Outcome, error) {
	var zero Outcome
	if in.Initial < 0 || in.Initial > in.Capacity {
		return zero, fmt.Errorf("invalid initial level")
	}
	tank := in.Initial
	for i, d := range in.Days {
		if len(d) != 2 || min(d[0], d[1]) < 0 {
			return zero, fmt.Errorf("invalid daily data")
		}
		tank += min(in.Capacity-tank, d[0])
		if d[1] > tank {
			return Outcome{i + 1, d[1] - tank, 0}, nil
		}
		tank -= d[1]
	}
	return Outcome{0, 0, tank}, nil
}
