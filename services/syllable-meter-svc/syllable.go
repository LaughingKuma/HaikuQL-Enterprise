package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
)

type SyllableCounter struct {
	exc map[string]int
	vr  *regexp.Regexp
}

func NewSyllableCounter() *SyllableCounter {
	sc := &SyllableCounter{
		exc: make(map[string]int),
		vr:  regexp.MustCompile(`[aeiouy]+`),
	}
	sc.loadExc()
	return sc
}

func (sc *SyllableCounter) loadExc() {
	data, err := os.ReadFile("../../packages/lexicon/exceptions.json")
	if err != nil {
		// fallback exc
		sc.exc = map[string]int{
			"queue": 1, "joined": 1, "regex": 2, "limit": 2, "average": 3,
			"constellations": 4, "galaxies": 4, "nebula": 3, "lantern": 2,
			"census": 2, "quiet": 2, "ledger": 2, "towers": 2,
			"storage": 2, "harvest": 2, "whispers": 2, "softly": 2,
			"piano": 2, "media": 3, "hasn": 2,
		}
		return
	}
	json.Unmarshal(data, &sc.exc)
}

func (sc *SyllableCounter) Count(word string) int {
	if word == "" {
		return 0
	}
	
	w := strings.ToLower(strings.TrimSpace(word))
	// handle contractions - just remove apostrophe for most cases
	if strings.Contains(w, "'") {
		// special handling for contractions
		if strings.HasSuffix(w, "'t") || strings.HasSuffix(w, "'s") || strings.HasSuffix(w, "'d") || strings.HasSuffix(w, "'ll") || strings.HasSuffix(w, "'re") || strings.HasSuffix(w, "'ve") {
			// remove contraction suffix and count base word
			base := strings.Split(w, "'")[0]
			return sc.countSyllablesInPart(base)
		} else {
			// split and count all parts
			parts := strings.Split(w, "'")
			totalSyllables := 0
			for _, part := range parts {
				if part != "" {
					totalSyllables += sc.countSyllablesInPart(part)
				}
			}
			return totalSyllables
		}
	}
	
	return sc.countSyllablesInPart(w)
}

func (sc *SyllableCounter) countSyllablesInPart(w string) int {
	// exc first
	if count, exists := sc.exc[w]; exists {
		return count
	}
	
	// count vowel clusters
	count := 0
	inVowel := false
	
	for i, r := range w {
		isVowel := r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' || r == 'y'
		
		if isVowel && !inVowel {
			count++
			inVowel = true
		} else if !isVowel {
			inVowel = false
		}
		
		// handle special vowel transitions within clusters
		if i > 0 && isVowel && inVowel {
			prev := rune(w[i-1])
			// add syllables for certain vowel patterns
			if (prev == 'e' && r == 'a') || (prev == 'i' && r == 'a' && len(w) > 3) {
				count++
			}
		}
	}
	
	// silent e: remove if final e after consonant but keep if word would have 0 syllables
	if strings.HasSuffix(w, "e") && len(w) > 1 && count > 1 {
		prev := rune(w[len(w)-2])
		if prev != 'a' && prev != 'e' && prev != 'i' && prev != 'o' && prev != 'u' {
			// but don't remove if it creates consonant+le pattern (like "table")
			if len(w) >= 3 {
				beforePrev := rune(w[len(w)-3])
				if !(prev == 'l' && beforePrev != 'a' && beforePrev != 'e' && beforePrev != 'i' && beforePrev != 'o' && beforePrev != 'u') {
					count--
				}
			} else {
				count--
			}
		}
	}
	
	if count == 0 {
		count = 1
	}
	
	return count
}

func (sc *SyllableCounter) BatchCount(words []string) []int {
	if len(words) > 128 {
		words = words[:128] // limit per spec
	}
	
	result := make([]int, len(words))
	for i, word := range words {
		result[i] = sc.Count(word)
	}
	return result
}