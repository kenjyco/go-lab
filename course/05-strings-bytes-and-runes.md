# Chapter 05 — Strings, bytes, and runes

[Course index](README.md) · Previous: [Functions, control, and example tests](04-functions-control-and-example-tests.md) · Next: [Arrays, slices, and backing storage](06-arrays-slices-and-backing-storage.md)

## Prerequisites and the central question

You’ll use short declarations, receive two results from a function, and trace a loop one iteration at a time. Keep the distinction between a variable and the value it holds in mind, too.

**What unit does each string operation measure?** A string stores bytes. Decoding UTF-8 turns those bytes into Unicode code points, represented in Go as runes. Neither unit necessarily matches what a reader sees as one character: a letter and a separate combining accent can look like one character even though they are two code points. This chapter works with bytes and runes, not with grouping code points into visible characters.

## Replay discipline

Use Go 1.27 or newer. Run each command from the repository root containing `go.mod`. The excerpts show the statements inside `main`; each links to the complete file with its imports.

Predict the original output, then run the example and compare. For each follow-up, use a [disposable practice checkout](README.md#create-a-disposable-practice-checkout): apply the labeled alternative at the same location in that copy and rerun the same command from its root. Start from the unchanged example for each edit. These are `go run` programs, so you compare the results yourself rather than relying on a test assertion.

## 1. Start with storage: length and indexing count bytes

In the [byte indexing example](../lessons/030-string-bytes/main.go), `len(s)` asks for the length of `s`, and `s[0]` reads the value at offset zero, the start of the string. `fmt.Println` prints the two results on one line, separated by a space.

```go
	// Index 0 is within bounds for both "A" and "é".
	s := "A"
	fmt.Println(len(s), s[0])
```

**Question** What length will the program print? Will the second result appear as `A` or as a number?

```sh
go run ./lessons/030-string-bytes/main.go
```

**Original output**

```text
1 65
```

**Answer** `A` takes one byte. That byte has the integer value 65, which `fmt.Println` prints numerically.

Try a non-ASCII letter in the same [byte-indexing program](../lessons/030-string-bytes/main.go). Change only the initializer.

**Original line**

```go
	s := "A"
```

**Replacement line**

```go
	s := "é"
```

**Question** What length do you expect now? Does the value at offset zero represent the entire letter or just part of its encoding?

**Output after the edit**

```text
2 195
```

**Answer** The UTF-8 encoding of `é` uses two bytes, so `len(s)` returns 2. The index still reads one byte, whose value is 195. It does not decode the letter. The same rule applies to both inputs: valid byte offsets start at zero and stop before `len(s)`.

## 2. Reading an element does not make it assignable

The [string immutability example](../lessons/031-immutable-string/main.go) isolates the indexed read. The brackets select a byte for `fmt.Println`; there’s no length calculation this time.

```go
	s := "A"
	fmt.Println(s[0])
```

**Question** What value will the print read at offset zero?

```sh
go run ./lessons/031-immutable-string/main.go
```

**Original output**

```text
65
```

**Answer** The first byte still has the value 65. Now try using the same index expression to the left of `=`, where an assignment expects a destination. Insert one statement between the declaration and the print.

**Original region**

```go
	s := "A"
	fmt.Println(s[0])
```

**Replacement region**

```go
	s := "A"
	s[0] = 66
	fmt.Println(s[0])
```

**Question** Will `go run` reach the print? If it does, what number will it print? If not, at what stage will it stop?

**Compiler diagnostic after the edit**

```text
cannot assign to s[0] (neither addressable nor a map index expression)
```

**Answer** The compiler rejects the assignment. The command exits nonzero with no stdout; this is not a panic because `main` never runs. String values are immutable: `s[0]` can read a byte but cannot designate a byte to overwrite. Assigning a different string to `s` would replace the value held by the variable, not change the bytes of the old value.

## 3. Decode text to count code points, not storage units

The [rune-counting example](../lessons/032-byte-rune-counts/main.go) measures one string in two ways. `len` counts stored bytes, and `utf8.RuneCountInString` from the `unicode/utf8` package counts runes by interpreting the bytes as UTF-8. The names `byte` and `rune` are aliases for `uint8` and `int32`, respectively. Both are integer types; a rune in this example represents a decoded code point, not its encoded bytes.

```go
	s := "go"
	fmt.Println(len(s), utf8.RuneCountInString(s))
```

**Question** What two counts will `"go"` produce? Which count will appear first?

```sh
go run ./lessons/032-byte-rune-counts/main.go
```

**Original output**

```text
2 2
```

**Answer** The byte count comes first. Each of `g` and `o` is one code point encoded in one byte, so both counts happen to be 2.

Try the same pair of measurements on `"é"`.

**Original line**

```go
	s := "go"
```

**Replacement line**

```go
	s := "é"
```

**Question** Which of the two counts, if either, changes when you replace the string?

**Output after the edit**

```text
2 1
```

**Answer** Only the rune count changes. UTF-8 is variable-width: two bytes can encode two code points as in `"go"`, or one as in `"é"`. Choose the operation based on whether you need the storage length or the decoded count.

A string need not hold valid UTF-8. [`utf8.RuneCountInString`](https://pkg.go.dev/unicode/utf8#RuneCountInString) counts erroneous or truncated encodings as runes of width one byte, so a count is not a validity check. Nor does it tell you how many characters a reader perceives.

## 4. One decoding step returns a value and a distance

The [first-rune example](../lessons/033-decode-first-rune/main.go) looks at the start of a string instead of counting through it. In `r, width := ...`, the first result initializes `r` and the second initializes `width`.

```go
	// An invalid leading encoding returns RuneError, width 1; empty input returns RuneError, width 0.
	r, width := utf8.DecodeRuneInString("éA")
	fmt.Println(r, width)
```

**Question** How much of `"éA"` do you expect `width` to account for? Will the first number match the first byte you saw when indexing `"é"`?

```sh
go run ./lessons/033-decode-first-rune/main.go
```

**Original output**

```text
233 2
```

**Answer** The decoder starts at byte zero and reads the two bytes that encode `é`. It returns the code point U+00E9 as a rune, printed here as decimal 233, and the number of bytes it consumed, 2. The following `A` is not decoded. The values 195 from indexing and 233 from decoding differ because the first is one encoded byte and the second is the decoded code point.

Try moving `A` to the front without changing the rest of the statement.

**Original line**

```go
	r, width := utf8.DecodeRuneInString("éA")
```

**Replacement line**

```go
	r, width := utf8.DecodeRuneInString("Aé")
```

**Question** The two inputs contain the same letters. Which results, if any, change when their order changes?

**Output after the edit**

```text
65 1
```

**Answer** Both change. The first rune is now `A`, whose code point is 65 and whose UTF-8 encoding takes one byte. The total byte length has not changed, but it does not determine the width of the first encoding.

The comment describes two other cases in the [`utf8.DecodeRuneInString`](https://pkg.go.dev/unicode/utf8#DecodeRuneInString) contract: an invalid leading encoding returns `RuneError` and advances one byte, whereas empty input returns `RuneError` with width zero. Neither case occurs in these runs.

## 5. String range combines decoded values with byte positions

In the [string range example](../lessons/034-string-range/main.go), `for i, r := range ...` walks the string in order. The two names receive a position and a decoded rune on each iteration. The body prints one pair per line.

```go
	for i, r := range "éA" {
		fmt.Println(i, r)
	}
```

**Question** What pairs will the loop print? Does the second position follow from the number of runes already visited or from how much storage they occupied?

```sh
go run ./lessons/034-string-range/main.go
```

**Original output**

```text
0 233
2 65
```

**Answer** The first value on each line is the byte offset where the current rune begins. The first encoding takes up offsets zero and one, so the next decoding starts at offset two.

| Iteration | Starting byte offset `i` | Decoded rune `r` | Bytes occupied by that encoding |
| --- | --- | --- | --- |
| First | 0 | 233 | 2 |
| Second | 2 | 65 | 1 |

The width explains the move to the next offset; `range` does not supply it as a third result. There is no separate iteration for the second byte of `é`.

Use the same reversal as in the explicit decoding example, this time changing only the range expression.

**Original line**

```go
	for i, r := range "éA" {
```

**Replacement line**

```go
	for i, r := range "Aé" {
```

**Question** How many lines will print now? At what offset will each rune appear?

**Output after the edit**

```text
0 65
1 233
```

**Answer** There are still two iterations. `A` starts at byte zero and uses one byte, so `é` starts at byte one. The offset follows the encoding widths, not an iteration counter. Both inputs here are valid UTF-8.

## Comprehension checks

**Question** Why does indexing print 195 while decoding prints 233 for the same initial letter?

**Answer** [Byte indexing](../lessons/030-string-bytes/main.go) reads the first byte of the UTF-8 encoding. [Decoding the first rune](../lessons/033-decode-first-rune/main.go) reads the complete encoding and returns the code point.

**Question** Does the attempted assignment to `s[0]` run and then panic? How is it different from assigning to `s`?

**Answer** No. The [string immutability example](../lessons/031-immutable-string/main.go) with the edit fails to compile because a string byte is not an assignment destination. Assigning to `s` would instead change which string value the variable holds.

**Question** Does the `2 2` result show that byte count always equals rune count? Can either count stand in for a count of characters as a reader sees them?

**Answer** No. In the [rune-counting program](../lessons/032-byte-rune-counts/main.go), `"go"` has two one-byte encodings and `"é"` has one two-byte encoding. Neither measurement, in general, counts user-perceived characters.

**Question** Why does the loop skip position 1 for `"éA"` but print it for `"Aé"`?

**Answer** When [ranging over a string](../lessons/034-string-range/main.go), each position marks the start of an encoding. The first encoding occupies two bytes in `"éA"` and one in `"Aé"`, so the second starts at byte two or byte one, respectively.

Carry two questions into arrays and slices: what unit does an index select, and does that index expression let you change the selected value?
