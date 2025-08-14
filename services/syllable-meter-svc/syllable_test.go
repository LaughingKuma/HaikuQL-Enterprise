package main

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestSyllableCounter_BasicCounting(t *testing.T) {
	sc := NewSyllableCounter()
	
	// basic cases
	assert.Equal(t, 1, sc.Count("cat"))
	assert.Equal(t, 2, sc.Count("hello"))
	assert.Equal(t, 3, sc.Count("computer"))
	assert.Equal(t, 1, sc.Count("dog"))
}

func TestSyllableCounter_SilentE(t *testing.T) {
	sc := NewSyllableCounter()
	
	// silent e rule
	assert.Equal(t, 1, sc.Count("hope"))
	assert.Equal(t, 1, sc.Count("made"))
	assert.Equal(t, 2, sc.Count("table"))
	assert.Equal(t, 1, sc.Count("ike"))
	
	// but not when e follows vowel
	assert.Equal(t, 2, sc.Count("create"))
	assert.Equal(t, 1, sc.Count("tree"))
}

func TestSyllableCounter_YAsVowel(t *testing.T) {
	sc := NewSyllableCounter()
	
	// y as vowel
	assert.Equal(t, 2, sc.Count("happy"))
	assert.Equal(t, 2, sc.Count("system"))
	assert.Equal(t, 1, sc.Count("try"))
	assert.Equal(t, 1, sc.Count("my"))
}

func TestSyllableCounter_Exceptions(t *testing.T) {
	sc := NewSyllableCounter()
	
	// exception map takes precedence
	assert.Equal(t, 1, sc.Count("queue"))
	assert.Equal(t, 1, sc.Count("joined"))
	assert.Equal(t, 2, sc.Count("regex"))
	assert.Equal(t, 2, sc.Count("limit"))
	assert.Equal(t, 3, sc.Count("average"))
	assert.Equal(t, 4, sc.Count("constellations"))
	assert.Equal(t, 4, sc.Count("galaxies"))
	assert.Equal(t, 3, sc.Count("nebula"))
	assert.Equal(t, 2, sc.Count("lantern"))
}

func TestSyllableCounter_EdgeCases(t *testing.T) {
	sc := NewSyllableCounter()
	
	// empty
	assert.Equal(t, 0, sc.Count(""))
	
	// single vowel
	assert.Equal(t, 1, sc.Count("a"))
	assert.Equal(t, 1, sc.Count("I"))
	
	// consonant clusters
	assert.Equal(t, 1, sc.Count("strength"))
	assert.Equal(t, 1, sc.Count("through"))
	
	// multiple vowels together
	assert.Equal(t, 2, sc.Count("piano"))
	assert.Equal(t, 3, sc.Count("media"))
}

func TestSyllableCounter_Normalization(t *testing.T) {
	sc := NewSyllableCounter()
	
	// case insensitive
	assert.Equal(t, sc.Count("hello"), sc.Count("HELLO"))
	assert.Equal(t, sc.Count("Computer"), sc.Count("computer"))
	
	// apostrophes preserved but don't affect count
	assert.Equal(t, 1, sc.Count("don't"))
	assert.Equal(t, 2, sc.Count("hasn't"))
}

func TestBatchCount(t *testing.T) {
	sc := NewSyllableCounter()
	
	words := []string{"hello", "world", "test", "constellations"}
	expected := []int{2, 1, 1, 4}
	
	result := sc.BatchCount(words)
	assert.Equal(t, expected, result)
}

func TestBatchCount_EmptyInput(t *testing.T) {
	sc := NewSyllableCounter()
	
	result := sc.BatchCount([]string{})
	assert.Equal(t, []int{}, result)
}

func TestBatchCount_MaxWords(t *testing.T) {
	sc := NewSyllableCounter()
	
	// max 128 words per spec
	words := make([]string, 129)
	for i := range words {
		words[i] = "test"
	}
	
	result := sc.BatchCount(words)
	assert.Len(t, result, 128) // should truncate
}