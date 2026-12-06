package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"math_skill/helper"
)

var showHelp bool

func usage(w io.Writer) {
	fmt.Fprintf(w, "Usage: %s <file>\n\n", os.Args[0])
	fmt.Fprintln(w, "Reads one integer per line from <file> and prints the average,")
	fmt.Fprintln(w, "median, variance, and standard deviation of the values.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Options:")
	fmt.Fprintf(w, "  -h, --help    Show this help message and exit\n")
}

func fail(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}

func main() {
	flag.BoolVar(&showHelp, "help", false, "Show this help message and exit")
	flag.BoolVar(&showHelp, "h", false, "Show this help message and exit")
	flag.Usage = func() { usage(os.Stderr) }
	flag.Parse()

	if showHelp {
		usage(os.Stdout)
		os.Exit(0)
	}

	args := flag.Args()
	if len(args) != 1 {
		usage(os.Stderr)
		os.Exit(2)
	}

	path := args[0]

	content, err := os.ReadFile(path)
	if err != nil {
		fail("cannot read file %q: %v", path, err)
	}

	if len(content) == 0 {
		fail("input file %q is empty", path)
	}

	data := strings.Split(string(content), "\n")
	numbers := []int{}
	for i, line := range data {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		number, err := strconv.Atoi(line)
		if err != nil {
			fail("malformed input on line %d: %q is not a valid integer", i+1, line)
		}
		numbers = append(numbers, number)
	}

	if len(numbers) == 0 {
		fail("input file %q contains no numbers", path)
	}

	average := helper.Average(numbers)
	fmt.Println("Average:", average)

	median := helper.Median(numbers)
	fmt.Println("Median:", median)

	variance := helper.Variance(numbers, average)
	fmt.Println("Variance:", variance)

	stdDev := math.Sqrt(float64(variance))
	fmt.Println("Standard Deviation:", int(stdDev))
}
