package main

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

// Пишите тесты в этом файле
func TestMaximum(t *testing.T) {
	sliceEmpty := make([]int, 0)
	maxEmpty := 0
	assert.Equal(t, maxEmpty, maximum(sliceEmpty))

	sliceOne := make([]int, 1)
	maxOne := sliceOne[0]
	assert.Equal(t, maxOne, maximum(sliceOne))

	sliceExample := []int{188, 65, 79, 45, 2, 44, 90, 2}
	assert.Equal(t, 188, maximum(sliceExample))

	sliceSss := []int{8, 8, 8, 8, 8, 8, 8, 8}
	assert.Equal(t, 8, maximum(sliceSss))

	sliceNegative := []int{-5, -99, -69, -32, -3}
	assert.Equal(t, -3, maximum(sliceNegative))

	sliceRepeat := []int{6, 7, 8, 9, 6, 7, 8, 9, 6, 7, 8, 9}
	assert.Equal(t, 9, maximum(sliceRepeat))

	sliceBig := make([]int, 1000000000)
	for i := range sliceBig {
		sliceBig[i] = i
	}
	assert.Equal(t, 999999999, maximum(sliceBig))
}

func TestGenerateRandomElements(t *testing.T) {
	assert.Nil(t, generateRandomElements(0))

	assert.Nil(t, generateRandomElements(-5))

	slice5 := generateRandomElements(5)
	assert.Equal(t, 5, len(slice5))

	sliceBig := generateRandomElements(1000000000)
	assert.Equal(t, 1000000000, len(sliceBig))
}
