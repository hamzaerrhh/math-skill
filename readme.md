# math-skill

A small Go command-line tool that reads one integer per line from a file and
prints basic statistics: average, median, variance, and standard deviation.

## Build

```sh
go build -o math-skill
```

## Usage

```sh
math-skill <file>
math-skill --help
```

The input file must contain one integer per line. Blank lines are ignored.

## Example

```sh
math-skill data.txt
```

Output:

```
Average: 415
Median: 450
Variance: 48563
Standard Deviation: 220
```

## Error handling

- Missing or unreadable files produce an error message and a non-zero exit code.
- Non-integer input lines produce an error message naming the offending line.
- Empty input produces an error message and a non-zero exit code.
