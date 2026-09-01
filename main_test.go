package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	num := []int{0, 1, 2, 8, 100, 500}
	for _, b := range num {
		s := generateRandomElements(b)
		require.Len(t, s, b, "неправильная длина")
	}

}

func TestMaxChunks(t *testing.T) {
	num := [][]int{
		{1, 3, 54, 57, 43},
		{1, 3, 1231, 57, 5676868},
		{},
		{1, 3, 54, 57, 345745674576, 43, 42352, 432534},
		{1, 3, 54, 57, 453463655466, 43, 43, 7, 88, 0, 213, 35, 6, 8, 89, 4, 3, 67},
	}
	s0 := maxChunks(num[0])
	assert.Equal(t, 57, s0)
	s1 := maxChunks(num[1])
	assert.Equal(t, 5676868, s1)
	s2 := maxChunks(num[2])
	assert.Equal(t, 0, s2)
	s3 := maxChunks(num[3])
	assert.Equal(t, 345745674576, s3)
	s4 := maxChunks(num[4])
	assert.Equal(t, 453463655466, s4)
}

func TestMaximum(t *testing.T) {
	num := [][]int{
		{1, 3, 54, 57, 43},
		{1, 3, 1231, 57, 5676868},
		{},
		{1, 3, 54, 57, 345745674576, 43, 42352, 432534},
		{1, 3, 54, 57, 453463655466, 43, 43, 7, 88, 0, 213, 35, 6, 8, 89, 4, 3, 67},
	}
	s0 := maximum(num[0])
	assert.Equal(t, 57, s0)
	s1 := maximum(num[1])
	assert.Equal(t, 5676868, s1)
	s2 := maximum(num[2])
	assert.Equal(t, 0, s2)
	s3 := maximum(num[3])
	assert.Equal(t, 345745674576, s3)
	s4 := maximum(num[4])
	assert.Equal(t, 453463655466, s4)
}
