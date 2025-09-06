package main

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMaximum(t *testing.T) {
	testStruct := []struct {
		data []int
		want int
	}{
		{[]int{}, 0},              // empty
		{[]int{5}, 5},             // one element
		{[]int{1, 2, 3, 4, 5}, 5}, // average elements
		{[]int{-1, -2, -3}, -1},   // negative numbers
		{[]int{10, 10, 10}, 10},   // identical numbers
	}

	for _, ts := range testStruct {
		got := maximum(ts.data)
		assert.Equal(t, ts.want, got)
	}
}

func TestGenerateRandomElements(t *testing.T) {
	sizes := []int{0, 1, 10, 100, 1000, 10000}

	for _, size := range sizes {
		slice := generateRandomElements(size)
		require.Equal(t, size, len(slice))
	}
}

func TestMaxChunks(t *testing.T) {
	testStruct := []struct {
		data []int
		want int
	}{
		{[]int{}, 0},              // empty
		{[]int{5}, 5},             // one element
		{[]int{1, 2, 3, 4, 5}, 5}, // average elements
		{[]int{-1, -2, -3}, -1},   // negative numbers
		{[]int{10, 10, 10}, 10},   // identical numbers
	}
	for _, ts := range testStruct {
		got := maximum(ts.data)
		assert.Equal(t, ts.want, got)
	}
}

func TestMaxChunksVSOne(t *testing.T) {
	sizes := []int{0, 1, 10, 100, 1000, 10000}
	for _, size := range sizes {
		numbers := generateRandomElements(size)
		expected := maximum(numbers)
		got := maxChunks(numbers)
		assert.Equal(t, expected, got,
			"the maximum number of streams should be the same as the number of single-streamed")
	}
}

func TestMaxChunksSmallSlice(t *testing.T) {
	data := []int{3, 1, 4, 2}
	expected := maximum(data)
	got := maxChunks(data)
	assert.Equal(t, expected, got)
}

func TestMaxChunksAllEqual(t *testing.T) {
	data := make([]int, 16)
	for i := range data {
		data[i] = 42
	}
	expected := 42
	got := maxChunks(data)
	assert.Equal(t, expected, got)
}

func TestMaxChunksNonMultipleOfChunks(t *testing.T) {
	data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11} // 11 elements
	expected := maximum(data)
	got := maxChunks(data)
	assert.Equal(t, expected, got)
}

func TestMaxChunksEdgeValues(t *testing.T) {
	data := []int{math.MinInt, -100, 0, 50, 100, math.MaxInt}
	expected := maximum(data)
	got := maxChunks(data)
	assert.Equal(t, expected, got)
}
