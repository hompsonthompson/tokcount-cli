# tokcount-cli

`tokcount` estimates the token cost of a corpus before it reaches a model. It ships no vocabulary: every rune is mapped to a small byte class and charged a fixed weight. That is enough to compare directories, spot oversized fixtures and keep prompt budgets in sight without pulling a tokenizer into CI.

## Behaviour

- ASCII letters, digits and `_` cost 0.25 tokens per rune, roughly four characters per token.
- Other ASCII punctuation costs 0.5 tokens per rune.
- CJK, Hangul and compatibility ideographs cost 1.5 tokens per rune.
- Whitespace costs nothing; it is assumed to fold into neighbouring tokens.
- Invalid UTF-8 bytes count as punctuation so totals stay finite.
- Directories are walked recursively and `.git` is skipped.
- `-top N` keeps the N heaviest files while the total still covers everything.

## Usage

```
go run . corpus/ -json
```

```json
{
  "files": [
    {"path": "corpus/notes.md", "bytes": 1841, "runes": 1841, "lines": 42, "tokens": 431, "bytes_per_token": 4.27}
  ],
  "total": {"path": "total", "bytes": 1841, "runes": 1841, "lines": 42, "tokens": 431, "bytes_per_token": 4.27}
}
```

## Caveats

- The weights are a heuristic, not a tokenizer; expect 10-20% drift from byte-pair vocabularies.
- Binary files are counted byte by byte, so filter them out before summing a tree.
- Counts are rounded per file, which can make the aggregate smaller than the sum of rows.
- The process exits 1 on unreadable paths or bad flags.

## Tests

```
go test ./...
```

Source: https://github.com/hompsonthompson/tokcount-cli
