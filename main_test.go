package main

import "testing"

// Пишите тесты в этом файле

func TestGenerateRandomElements(t *testing.T) {
	result := generateRandomElements(10)
	if len(result) != 10 {
		t.Errorf("ждем 10, имеем %d", len(result))
	}
}

func TestGenerateRandomElementsZero(t *testing.T) {
	result := generateRandomElements(0)
	if len(result) != 0 {
		t.Errorf("ждем нулевой, имеем %d", len(result))
	}
}

func TestGenerateRandomElementsNegative(t *testing.T) {
	result := generateRandomElements(-5)
	if len(result) != 0 {
		t.Errorf("ждем отрицательный, имеем %d", len(result))
	}
}

func TestGenerateRandomElementsOne(t *testing.T) {
	result := generateRandomElements(1)
	if len(result) != 1 {
		t.Errorf("ожидаем 1, имеем %d", len(result))
	}
}

func TestMaximum(t *testing.T) {
	data := []int{3, 1, 4, 1, 5, 9, 2, 6}
	result := maximum(data)
	if result != 9 {
		t.Errorf("ожидаем 9, имеем %d", result)
	}
}

func TestMaximumEmpty(t *testing.T) {
	result := maximum([]int{})
	if result != 0 {
		t.Errorf("ожидаем пустой, имеем %d", result)
	}
}

func TestMaximumOne(t *testing.T) {
	result := maximum([]int{42})
	if result != 42 {
		t.Errorf("ожидаем 42, имеем %d", result)
	}
}

func TestMaximumAll(t *testing.T) {
	data := []int{7, 7, 7, 7}
	result := maximum(data)
	if result != 7 {
		t.Errorf("ожидаем 7, имеем %d", result)
	}
}

func TestMaximumMax(t *testing.T) {
	data := []int{100, 2, 3, 4}
	result := maximum(data)
	if result != 100 {
		t.Errorf("ожидаем 100, имеем %d", result)
	}
}

func TestMaximumMaxLast(t *testing.T) {
	data := []int{1, 2, 3, 100}
	result := maximum(data)
	if result != 100 {
		t.Errorf("ожидаем 100, имеем %d", result)
	}
}
