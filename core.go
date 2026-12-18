package main

// ara1960 Mediterranean Diet Notebook — core logic (stdlib only).

import (
	"fmt"
	"math"
)

type Input struct {
	People       float64 `json:"people"`
	Days         float64 `json:"days"`
	FishMeals    float64 `json:"fish_meals"`
	LegumeMeals  float64 `json:"legume_meals"`
	RedMeatMeals float64 `json:"red_meat_meals"`
}

type Result struct {
	People       float64  `json:"people"`
	Days         float64  `json:"days"`
	OliveOilML   float64  `json:"olive_oil_ml"`
	VegetablesKg float64  `json:"vegetables_kg"`
	FruitKg      float64  `json:"fruit_kg"`
	WholeGrainsG float64  `json:"whole_grains_g"`
	LegumesDryG  float64  `json:"legumes_dry_g"`
	FishG        float64  `json:"fish_g"`
	RedMeatG     float64  `json:"red_meat_g"`
	NutsG        float64  `json:"nuts_g"`
	PatternScore float64  `json:"pattern_score"`
	Warnings     []string `json:"warnings"`
}

func demoInput() Input {
	return Input{People: 4, Days: 7, FishMeals: 2, LegumeMeals: 3, RedMeatMeals: 1}
}
func round1(v float64) float64 { return math.Round(v*10) / 10 }

// planWeek estimates household quantities for a Mediterranean-style pattern.
// The score is descriptive only; this is a pantry notebook, not medical advice.
func plan(in Input) (Result, error) {
	if in.People < 1 || in.People > 50 {
		return Result{}, fmt.Errorf("people must be in [1, 50]")
	}
	if in.Days < 1 || in.Days > 31 {
		return Result{}, fmt.Errorf("days must be in [1, 31]")
	}
	for name, v := range map[string]float64{"fish_meals": in.FishMeals, "legume_meals": in.LegumeMeals, "red_meat_meals": in.RedMeatMeals} {
		if v < 0 || v > 21 {
			return Result{}, fmt.Errorf("%s must be in [0, 21]", name)
		}
	}
	pd := in.People * in.Days
	weekScale := in.People * in.Days / 7
	score := 100.0
	warnings := []string{}
	if in.FishMeals < 2 {
		score -= (2 - in.FishMeals) * 8
		warnings = append(warnings, "low_fish")
	}
	if in.LegumeMeals < 3 {
		score -= (3 - in.LegumeMeals) * 7
		warnings = append(warnings, "low_legumes")
	}
	if in.RedMeatMeals > 1 {
		score -= (in.RedMeatMeals - 1) * 10
		warnings = append(warnings, "frequent_red_meat")
	}
	if score < 0 {
		score = 0
	}
	warnings = append(warnings, "pattern_note")
	return Result{
		People: in.People, Days: in.Days,
		OliveOilML: round1(30 * pd), VegetablesKg: round1(0.4 * pd), FruitKg: round1(0.2 * pd),
		WholeGrainsG: round1(150 * pd), LegumesDryG: round1(in.LegumeMeals * 80 * weekScale),
		FishG: round1(in.FishMeals * 140 * weekScale), RedMeatG: round1(in.RedMeatMeals * 120 * weekScale),
		NutsG: round1(30 * pd), PatternScore: round1(score), Warnings: warnings,
	}, nil
}
