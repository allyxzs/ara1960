package main

import "testing"

func TestDemoWeek(t *testing.T) {
	res, err := plan(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if res.OliveOilML != 840 || res.VegetablesKg != 11.2 || res.FishG != 1120 || res.PatternScore != 100 {
		t.Fatalf("unexpected demo: %+v", res)
	}
}
func TestScorePenalties(t *testing.T) {
	res, _ := plan(Input{People: 1, Days: 7, FishMeals: 0, LegumeMeals: 0, RedMeatMeals: 4})
	if res.PatternScore != 33 {
		t.Fatalf("score=%v want 33", res.PatternScore)
	}
	if len(res.Warnings) != 4 {
		t.Fatalf("warnings=%v", res.Warnings)
	}
}
func TestValidation(t *testing.T) {
	for _, in := range []Input{{People: 0, Days: 7}, {People: 2, Days: 0}, {People: 2, Days: 7, FishMeals: 99}} {
		if _, err := plan(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}
func TestScaling(t *testing.T) {
	a, _ := plan(Input{People: 2, Days: 7, FishMeals: 2, LegumeMeals: 3, RedMeatMeals: 1})
	b, _ := plan(Input{People: 4, Days: 7, FishMeals: 2, LegumeMeals: 3, RedMeatMeals: 1})
	if b.OliveOilML != 2*a.OliveOilML || b.LegumesDryG != 2*a.LegumesDryG {
		t.Fatal("scaling broken")
	}
}
