# Go-Reloaded — Project Explanation

## What Is This Project?

Go-Reloaded is a **text editing tool** written in Go. You give it a text file with special instructions embedded in it, and it produces a cleaned-up, corrected version of that text in a new file.

Think of it like a smart find-and-replace on steroids — it can convert numbers, change letter casing, fix punctuation spacing, format quotes, and even fix grammar (`a` → `an`).

### How to Run It

```bash
go run . input.txt output.txt
```

- `input.txt` — the file containing text with special markers
- `output.txt` — where the cleaned-up text gets written

---

## The Special Markers (What the Tool Understands)

### 1. `(hex)` — Hexadecimal to Decimal

If a word is followed by `(hex)`, the tool treats that word as a **hexadecimal number** and converts it to a normal (decimal) number.

```
Input:  "1E (hex) files were added"
Output: "30 files were added"
```

**How it works:** `1E` in hex = `1×16 + 14 = 30`. The tool uses Go's `strconv.ParseInt(word, 16, 64)` to do this conversion automatically.

---

### 2. `(bin)` — Binary to Decimal

Same idea, but for **binary numbers** (numbers made of only `0`s and `1`s).

```
Input:  "It has been 10 (bin) years"
Output: "It has been 2 years"
```

**How it works:** `10` in binary = `1×2 + 0 = 2`. The tool uses `strconv.ParseInt(word, 2, 64)`.

---

### 3. `(up)`, `(low)`, `(cap)` — Change Letter Case

These markers change the **casing** of the word(s) before them:

| Marker | Effect | Example |
|--------|--------|---------|
| `(up)` | UPPERCASE | `go (up)` → `GO` |
| `(low)` | lowercase | `SHOUTING (low)` → `shouting` |
| `(cap)` | Capitalize (first letter upper) | `bridge (cap)` → `Bridge` |

#### With a Number — Affect Multiple Words

You can add a number to affect more than one word:

```
Input:  "This is so exciting (up, 2)"
Output: "This is SO EXCITING"
```

Here `(up, 2)` means: take the **2 words before** this marker and make them uppercase.

```
Input:  "it was the age of foolishness (cap, 6)"
Output: "It Was The Age Of Foolishness"
```

`(cap, 6)` capitalizes the 6 words before it.

---

### 4. Punctuation Formatting

The tool makes sure punctuation marks (`. , ! ? : ;`) are **attached to the word before them** with a **space after** (if needed).

```
Input:  "I was sitting over there ,and then BAMM !!"
Output: "I was sitting over there, and then BAMM!!"
```

It also handles **groups of punctuation** like `...`:

```
Input:  "I was thinking ... You were right"
Output: "I was thinking... You were right"
```

The dots get pulled together and attached to the previous word.

---

### 5. Single Quote Formatting `' '`

Single quotes always come in pairs. The tool removes extra spaces inside them:

```
Input:  "I am exactly how they describe me: ' awesome '"
Output: "I am exactly how they describe me: 'awesome'"
```

With multiple words inside:

```
Input:  "' I am the most well-known homosexual in the world '"
Output: "'I am the most well-known homosexual in the world'"
```

---

### 6. Article Correction (`a` → `an`)

In English, we say "**an** apple" not "**a** apple". The tool automatically fixes this — if `a` comes before a word starting with a vowel (`a, e, i, o, u`) or `h`, it becomes `an`.

```
Input:  "There it was. A amazing rock!"
Output: "There it was. An amazing rock!"
```

---

## How the Code Works (The Pipeline)

The entire program follows a simple **pipeline** pattern. The text goes through 7 steps, one after another, like an assembly line:

```
Raw Text
   │
   ▼
1. Convert hex numbers      ──→  "1E (hex)" becomes "30"
   │
   ▼
2. Convert binary numbers   ──→  "10 (bin)" becomes "2"
   │
   ▼
3. Apply case flags         ──→  "(up)", "(low)", "(cap)" transform words
   │
   ▼
4. Fix punctuation spacing  ──→  " ," becomes ","  and  ". . ." becomes "..."
   │
   ▼
5. Fix quotes               ──→  "' word '" becomes "'word'"
   │
   ▼
6. Fix articles             ──→  "a apple" becomes "an apple"
   │
   ▼
7. Clean up extra spaces    ──→  Multiple spaces become single spaces
   │
   ▼
Final Text
```

### Why This Order Matters

The order is important! For example:
- **Hex/Bin must come first** — because after converting `1E (hex)` to `30`, there's no more `(hex)` marker to confuse later steps
- **Case flags before punctuation** — because `(up)` etc. need to be removed before we fix punctuation spacing
- **Articles last** — because earlier steps might change words (e.g., making them lowercase), which could affect whether `a` or `an` is correct

---

## Code Structure

The project has just **3 files**:

### `go.mod`
Declares this is a Go module. No external dependencies — only Go standard library packages are used.

### `main.go` (~260 lines)
Contains everything:

| Function | What It Does |
|----------|-------------|
| `main()` | Reads input file, calls `ProcessText()`, writes output file |
| `ProcessText()` | Runs the 7-step pipeline |
| `convertHex()` | Finds `word (hex)` patterns and converts to decimal |
| `convertBin()` | Finds `word (bin)` patterns and converts to decimal |
| `applyCaseFlags()` | Finds `(up)`, `(low)`, `(cap)` markers and transforms words |
| `transformPrevWords()` | Helper that actually changes the N words before a flag |
| `splitKeepSeps()` | Splits text into words while remembering the spaces between them |
| `capitalize()` | Uppercases just the first letter of a word |
| `fixPunctuation()` | Attaches punctuation to previous word, ensures space after |
| `fixQuotes()` | Pairs up `'` marks and removes inner spaces |
| `fixArticles()` | Changes `a` to `an` before vowels/h |
| `cleanSpaces()` | Collapses multiple spaces into one |

### `main_test.go`
Contains **25 test cases** covering every feature, including all 4 audit scenarios.

---

## Key Techniques Used

### Regular Expressions (Regex)
Almost every transformation uses **regex** to find patterns in the text. For example:
- `\b[0-9a-fA-F]+\s+\(hex\)` finds a hex number followed by `(hex)`
- `(?i)\((up|low|cap),\s*(\d+)\)` finds case flags with optional numbers

### `strings` and `strconv` Packages
- `strings.ToUpper()`, `strings.ToLower()` — for case conversion
- `strconv.ParseInt()` — for hex/binary to decimal conversion
- `strings.TrimRight()`, `strings.TrimSpace()` — for cleaning whitespace

### Processing One Match at a Time
For case flags, the tool processes **one flag at a time** in a loop rather than trying to replace all at once. This is important because each replacement changes the text, and we need the updated text for the next replacement.

---

## Running the Tests

```bash
cd /home/gamp/public/go-reloaded
go test -v ./...
```

This runs all 25 test cases and shows each one passing or failing.
