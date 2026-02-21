package main

import "testing"

func TestProcessText(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		// === Hex conversion ===
		{
			name:     "hex conversion",
			input:    "Simply add 42 (hex) and you will see the result.",
			expected: "Simply add 66 and you will see the result.",
		},
		{
			name:     "hex conversion 1E",
			input:    "1E (hex) files were added",
			expected: "30 files were added",
		},
		// === Bin conversion ===
		{
			name:     "bin conversion",
			input:    "It has been 10 (bin) years",
			expected: "It has been 2 years",
		},
		{
			name:     "bin conversion 101",
			input:    "I have to pack 101 (bin) outfits.",
			expected: "I have to pack 5 outfits.",
		},
		// === Uppercase ===
		{
			name:     "simple up",
			input:    "Ready, set, go (up) !",
			expected: "Ready, set, GO!",
		},
		{
			name:     "up with number",
			input:    "This is so exciting (up, 2)",
			expected: "This is SO EXCITING",
		},
		// === Lowercase ===
		{
			name:     "simple low",
			input:    "I should stop SHOUTING (low)",
			expected: "I should stop shouting",
		},
		{
			name:     "low with number",
			input:    "BREAKFAST IN BED (low, 3)",
			expected: "breakfast in bed",
		},
		// === Capitalize ===
		{
			name:     "simple cap",
			input:    "Welcome to the Brooklyn bridge (cap)",
			expected: "Welcome to the Brooklyn Bridge",
		},
		{
			name:     "cap with number",
			input:    "harold wilson (cap, 2)",
			expected: "Harold Wilson",
		},
		// === Punctuation ===
		{
			name:     "punctuation spacing",
			input:    "I was sitting over there ,and then BAMM !!",
			expected: "I was sitting over there, and then BAMM!!",
		},
		{
			name:     "punctuation ellipsis",
			input:    "I was thinking ... You were right",
			expected: "I was thinking... You were right",
		},
		{
			name:     "punctuation dot",
			input:    "sad backwards is das . And",
			expected: "sad backwards is das. And",
		},
		// === Quotes ===
		{
			name:     "single word quotes",
			input:    "I am exactly how they describe me: ' awesome '",
			expected: "I am exactly how they describe me: 'awesome'",
		},
		{
			name:     "multi word quotes",
			input:    "As Elton John said: ' I am the most well-known homosexual in the world '",
			expected: "As Elton John said: 'I am the most well-known homosexual in the world'",
		},
		// === Articles ===
		{
			name:     "a to an before vowel",
			input:    "There it was. A amazing rock!",
			expected: "There it was. An amazing rock!",
		},
		{
			name:     "a to an before h",
			input:    "This is a honest mistake",
			expected: "This is an honest mistake",
		},
		// === Audit test cases ===
		{
			name:     "audit 1",
			input:    "If I make you BREAKFAST IN BED (low, 3) just say thank you instead of: how (cap) did you get in my house (up, 2) ?",
			expected: "If I make you breakfast in bed just say thank you instead of: How did you get in MY HOUSE?",
		},
		{
			name:     "audit 2",
			input:    "I have to pack 101 (bin) outfits. Packed 1a (hex) just to be sure",
			expected: "I have to pack 5 outfits. Packed 26 just to be sure",
		},
		{
			name:     "audit 3",
			input:    "Don not be sad ,because sad backwards is das . And das not good",
			expected: "Don not be sad, because sad backwards is das. And das not good",
		},
		{
			name:     "audit 4",
			input:    "harold wilson (cap, 2) : ' I am a optimist ,but a optimist who carries a raincoat . '",
			expected: "Harold Wilson: 'I am an optimist, but an optimist who carries a raincoat.'",
		},
		// === README examples ===
		{
			name:     "readme mixed example",
			input:    "it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.",
			expected: "It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair.",
		},
		{
			name:     "readme hex bin",
			input:    "Simply add 42 (hex) and 10 (bin) and you will see the result is 68.",
			expected: "Simply add 66 and 2 and you will see the result is 68.",
		},
		{
			name:     "readme untold story",
			input:    "There is no greater agony than bearing a untold story inside you.",
			expected: "There is no greater agony than bearing an untold story inside you.",
		},
		{
			name:     "readme punctuation boring",
			input:    "Punctuation tests are ... kinda boring ,what do you think ?",
			expected: "Punctuation tests are... kinda boring, what do you think?",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := ProcessText(tc.input)
			if result != tc.expected {
				t.Errorf("\nInput:    %q\nExpected: %q\nGot:      %q", tc.input, tc.expected, result)
			}
		})
	}
}
