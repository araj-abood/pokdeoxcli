package tests

import (
	"testing"

	"araj.com/pokdeoxcli/utils"
)

func TestCleanInput(t *testing.T) {

	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello   world    ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := utils.CleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Expected length of actual to be %d, but is %d", len(c.expected), len(actual))
			t.Fail()
		}

		for i := range actual {
			actualWord := actual[i]
			expectedWord := c.expected[i]

			if actualWord != expectedWord {
				t.Errorf("%s != %s", actualWord, expectedWord)
				t.Fail()
			}
		}
	}
}
