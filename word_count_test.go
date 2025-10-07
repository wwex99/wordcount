package wordcount

import (
	"reflect"
	"testing"
)

func TestWordCount(t *testing.T) {
	input := `I've been waitin' on this my whole life`
	expected := map[string]int{
		"I've":    1,
		"been":    1,
		"waitin'": 1,
		"on":      1,
		"this":    1,
		"my":      1,
		"whole":   1,
		"life":    1,
	}

	result := WordCount(input)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("WordCount(%q) = %v; want %v", input, result, expected)
	}
}
