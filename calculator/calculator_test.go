package calculator

import "testing"

func TestAdd(t *testing.T) {
	result := Add(2, 3)
	expected := 5
	if result != expected {
		t.Errorf("Add(2,3) = %d; want %d", result, expected)
	}

	result2 := Add(-3, 56)
	expected2 := 53
	if result2 != expected2 {
		t.Errorf("Add(-3,56) = %d; want %d", result2, expected2)
	}
}
