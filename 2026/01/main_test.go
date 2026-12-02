package main

import "testing"

func Test_Day1(t *testing.T) {
	input := []string{"57",
		"57",
		"55",
		"57",
		"76",
		"78",
		"57",
		"45",
		"43",
		"78",
		"43",
		"76",
		"43",
		"78",
		"57",
		"45",
		"57",
		"76",
		"43",
		"43",
		"76"}

	expected := 186276

	actual := day1(input)
	if actual != expected {
		t.Fatalf("Expected=%d; Actual=%d", expected, actual)
	}
}

func Test_Day2(t *testing.T) {
	input := []string{"57",
		"57",
		"55",
		"57",
		"76",
		"78",
		"57",
		"45",
		"43",
		"78",
		"43",
		"76",
		"43",
		"78",
		"57",
		"45",
		"57",
		"76",
		"43",
		"43",
		"76"}

	expected := 193050

	actual := day2(input)
	if actual != expected {
		t.Fatalf("Expected=%d; Actual=%d", expected, actual)
	}
}