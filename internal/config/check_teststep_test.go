package config

import "testing"

func TestCheckIsTestStep(t *testing.T) {
	cases := []struct {
		testStep, name string
		want           bool
	}{
		{"", "test", true},
		{"", "test:frontend", true},
		{"", "test:", false},
		{"", "tests", false},
		{"", "testdata", false},
		{"", "lint:test", false},
		{"", "contest", false},
		{"", "build:frontend", false},
		{"unit", "unit", true},
		{"unit", "unit:web", true},
		{"unit", "test", false},
		{"tests sin BD", "tests sin BD", true},
		{"tests sin BD", "tests sin BD:frontend", true},
	}
	for _, c := range cases {
		if got := (Check{TestStep: c.testStep}).IsTestStep(c.name); got != c.want {
			t.Errorf("test_step %q, paso %q: %v, quería %v", c.testStep, c.name, got, c.want)
		}
	}
}
