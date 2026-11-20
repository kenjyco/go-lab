# Chapter 05 — Strings, bytes, and runes

[Course index](README.md) · Previous: [Functions, control, and example tests](04-functions-control-and-example-tests.md) · Next: [Arrays, slices, and backing storage](06-arrays-slices-and-backing-storage.md)

## Prerequisites and the central question

You should be comfortable with variables versus their values, short declarations, receiving two function results, and tracing a finite loop. The previous chapter supplies those tools. Use them to ask: **what unit does a string operation measure?**

The answer is not always “characters.” We will separate three things: stored bytes, Unicode code points decoded from UTF-8, and the characters a reader perceives. The examples establish the first two; they do not implement a general algorithm for the third.

## Replay discipline

Use an installed **Go 1.27 or newer**, with every command starting at the repository root. `GOTOOLCHAIN=local` selects the installed toolchain rather than downloading a different one. The prefix notation below is POSIX shell syntax; in other shells, set the same environment variable using that shell’s syntax.

For each section, predict before running. Run the unchanged baseline, then make only the labeled **disposable hypothetical edit** in a disposable copy and repeat the identical command there. Compare stdout, stderr, and exit status directly; do not mask failure with a pipeline or a later command. Rerun the unchanged baseline afterward. Keep every controlled variant out of the baseline.

These programs are finite and nonblocking, so they need no external timeout. All successful runs below exit 0 with empty stderr. Output blocks show exact stdout, including a newline after each line. These lessons use `go run`, not executable Example tests: observing output here is not an automated assertion that the output is correct.

## 1. Start with storage: length and indexing count bytes

Read [byte indexing](../lessons/030-string-bytes/main.go). Extract:

```go
	s := "A"
	fmt.Println(len(s), s[0])
```

**Predict:** Does the second operand print the letter A or a number? What does the first operand count?

```sh
GOTOOLCHAIN=local go run ./lessons/030-string-bytes/main.go
```

Expected stdout:

```text
1 65
```

A Go string is a sequence of bytes. `len(s)` reports its byte length, and `s[0]` reads the byte at offset zero. The value of that byte is 65. `fmt.Println` prints this integer value numerically; it does not interpret it as a request to display a letter.

With ASCII text, one byte often corresponds to one familiar character, making the storage model easy to overlook. **Disposable hypothetical edit:** change only the initializer from `"A"` to `"é"`. Before repeating the command, decide whether the length remains 1 and whether the indexed value represents the complete letter.

Expected changed stdout:

```text
2 195
```

The literal `"é"` supplies a two-byte UTF-8 encoding. Indexing still reads exactly one byte, now 195. It does not decode the whole encoding. The changed length and changed byte value follow the same language rules as the baseline; no special non-ASCII indexing rule has been activated.

Keep the units attached to the numbers: **2 bytes**, **first byte 195**. Neither number is the Unicode code point of é. The [byte-indexing program](../lessons/030-string-bytes/main.go) deliberately keeps index zero in bounds for both inputs. The permitted byte positions run from zero through `len(s)-1`.

## 2. Reading an element does not make it assignable

Read [string immutability](../lessons/031-immutable-string/main.go). Extract:

```go
	s := "A"
	fmt.Println(s[0])
```

Predict the baseline, then run:

```sh
GOTOOLCHAIN=local go run ./lessons/031-immutable-string/main.go
```

Expected stdout:

```text
65
```

Now ask a separate question: because this expression can read a byte, can it also name a destination for assignment? **Disposable hypothetical edit:** insert only `s[0] = 66` immediately before the print, retaining everything else. Repeat the same command in the disposable copy.

The result is a **compile failure**, not a different printed number. Stdout is empty; `go run` exits nonzero (observed as 1), and the compiler diagnostic explains that assignment to `s[0]` is not allowed. Diagnostic paths and line numbers are not portable expected strings.

The mechanism is immutability: string contents cannot be changed after creation, and a string index expression is not an assignable destination. This differs from replacing the value held by the variable `s`. A variable may receive another string value without modifying the bytes of its previous value. That variable/value distinction is the same one used earlier for ordinary assignment; the [source comments](../lessons/031-immutable-string/main.go) make it explicit here.

Do not classify this as a panic: execution never reaches `main`. It is also not vet rejection or a test assertion failure, and no blocking or race is involved. Converting strings to mutable byte slices is outside this example; the lesson is the boundary itself, not a workaround.

## 3. Decode text to count code points, not storage units

Compare byte and rune counts in [counting runes](../lessons/032-byte-rune-counts/main.go). The library operation is `utf8.RuneCountInString`. Extract:

```go
	s := "go"
	fmt.Println(len(s), utf8.RuneCountInString(s))
```

Two useful type facts support this distinction: `byte` is an alias for `uint8`, and `rune` is an alias for `int32`. These are integer types, not objects that independently carry a text encoding. Here, the name rune describes the code-point values produced by decoding; a byte represents one storage unit.

**Predict:** For `"go"`, will counting bytes and counting decoded runes disagree?

```sh
GOTOOLCHAIN=local go run ./lessons/032-byte-rune-counts/main.go
```

Expected stdout:

```text
2 2
```

Each of these two ASCII letters has a one-byte UTF-8 encoding. Equal counts are therefore expected, but they do not make the operations interchangeable.

**Disposable hypothetical edit:** change only `s`’s initializer from `"go"` to `"é"`. Predict both counts before repeating the command.

```text
2 1
```

This contrast holds byte length constant while changing rune count. UTF-8 is variable-width: two bytes can encode two code points in `"go"`, or one code point in `"é"`. The language’s `len` operation measures storage length; the library’s rune-counting operation interprets that storage as UTF-8. Choosing between them is a question about the required unit, not about one being a more accurate version of the other.

Two limitations matter. First, arbitrary strings need not contain valid UTF-8. `RuneCountInString` treats erroneous or short encodings as single runes of width one byte; a returned count is not proof of valid text. Second, rune count is not a general count of user-perceived characters. See `go doc unicode/utf8.RuneCountInString` for the counting contract. Grapheme handling is outside this chapter: these replays establish byte and rune behavior, not a complete text-processing model.

## 4. One decoding step returns a value and a distance

Trace [the first decoding step](../lessons/033-decode-first-rune/main.go). Extract:

```go
	r, width := utf8.DecodeRuneInString("éA")
	fmt.Println(r, width)
```

Use the previous chapter’s positional-results model: the first result initializes `r`; the second initializes `width`. **Predict:** Does width describe the whole string, and does `r` equal the first byte `s[0]`?

```sh
GOTOOLCHAIN=local go run ./lessons/033-decode-first-rune/main.go
```

Expected stdout:

```text
233 2
```

Trace the call in order:

1. The input starts with the UTF-8 encoding of é.
2. Decoding that encoding yields Unicode code point U+00E9, whose decimal value is 233.
3. That decoding consumes two bytes, so the second result is 2.
4. `fmt.Println` prints the rune as an integer, not as the glyph é.

The following A is not decoded by this call. Width is the distance occupied by the first encoding, not a count of all input bytes or all input runes. This explains why 195 from indexing and 233 from decoding are both correct: they answer different questions about the same beginning of the string.

**Disposable hypothetical edit:** change only the call’s input from `"éA"` to `"Aé"`. Predict before repeating the command:

```text
65 1
```

The same two letters remain, but the first is now A. Only that first code point determines this call’s results: code point 65, consuming one byte. This controlled change shows why total string length cannot determine the first decoding width.

The contract in `go doc unicode/utf8.DecodeRuneInString` specifies `RuneError` with width 1 for an invalid leading encoding and `RuneError` with width 0 for empty input. These are documented boundary cases, not additional experiments here. Neither should be confused with the successful non-empty decodings above. Width is part of the result contract, not disposable decoration.

## 5. String range combines decoded values with byte positions

Follow [the byte positions produced by range](../lessons/034-string-range/main.go). Extract:

```go
	for i, r := range "éA" {
		fmt.Println(i, r)
	}
```

**Predict:** There are two code points. Must the printed positions therefore be 0 and 1?

```sh
GOTOOLCHAIN=local go run ./lessons/034-string-range/main.go
```

Expected stdout:

```text
0 233
2 65
```

String `range` yields a byte offset and a decoded rune, not two descriptions in the same unit. The first iteration starts at byte zero and yields 233. Because that encoding occupies two bytes, the next code point begins at byte two. The second iteration yields 65, then the loop finishes.

A worked trace makes the connection to explicit decoding visible:

| Iteration | Starting byte offset `i` | Decoded rune `r` | Bytes occupied by that encoding |
| --- | --- | --- | --- |
| First | 0 | 233 | 2 |
| Second | 2 | 65 | 1 |

The last column explains the next position; it is not an extra result supplied by `range`. There is no iteration starting at the second byte of é, because that byte is part of the encoding already consumed.

**Disposable hypothetical edit:** change only the range expression from `"éA"` to `"Aé"`. Before rerunning, reason from encoding widths rather than memorizing positions.

```text
0 65
1 233
```

A occupies one byte, so é now starts at byte one. The number of iterations stays two, while the second byte offset changes. Here `i` is a byte offset. It is neither a rune ordinal nor a promise of consecutive integers. This loop confines the experiment to valid input; no invalid-input range variant is needed.

## Comprehension checks

1. **Why does byte indexing print 195, while decoding prints 233 for the same initial letter?** Indexing reads the first encoded byte; decoding reconstructs the code point from its encoding. Both values are numeric, but their units differ. See [byte indexing](../lessons/030-string-bytes/main.go) and [decoding the first rune](../lessons/033-decode-first-rune/main.go).
2. **Does the failed assignment to `s[0]` run and then panic?** No. The compiler rejects the string element as an assignment destination before execution. Reassigning the variable would be a different operation. See [string immutability](../lessons/031-immutable-string/main.go).
3. **Does `2 2` in the byte and rune counts prove that byte count always equals rune count?** No. It reflects two one-byte encodings in this input. The controlled `"é"` case retains two bytes but has one rune. Neither result establishes a user-perceived character count. See [counting runes](../lessons/032-byte-rune-counts/main.go).
4. **Why does string range skip position 1 in the baseline but not in the variation?** Positions mark the starts of encodings. The first encoding consumes two bytes in `"éA"`, but one byte in `"Aé"`. See [ranging over byte positions](../lessons/034-string-range/main.go).

Carry forward one habit: label every count and position with its unit. In the next chapter, element storage and mutability become new questions; the fact that strings permit indexing must not be mistaken for a universal rule about what indexed values allow.
