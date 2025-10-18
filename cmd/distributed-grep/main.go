package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/K1la/gogrep/internal/distributed"
	"github.com/K1la/gogrep/internal/grep"
)

// intFlag — вспомогательный тип для целочисленных флагов (-A, -B, -C)
type intFlag struct {
	value   int
	setFlag bool
}

func (i *intFlag) Set(s string) error {
	var v int
	_, err := fmt.Sscan(s, &v)
	if err != nil {
		return err
	}
	i.value = v
	i.setFlag = true
	return nil
}

func (i *intFlag) String() string { return fmt.Sprintf("%d", i.value) }

func usage() {
	fmt.Fprintln(flag.CommandLine.Output(), "Usage: distributed-grep [OPTIONS] PATTERN [FILE]")
	fmt.Fprintln(flag.CommandLine.Output(), "")
	fmt.Fprintln(flag.CommandLine.Output(), "Distributed grep options:")
	fmt.Fprintln(flag.CommandLine.Output(), "  -coordinator string")
	fmt.Fprintln(flag.CommandLine.Output(), "        Coordinator address (default \"localhost:8080\")")
	fmt.Fprintln(flag.CommandLine.Output(), "  -timeout duration")
	fmt.Fprintln(flag.CommandLine.Output(), "        Request timeout (default 30s)")
	fmt.Fprintln(flag.CommandLine.Output(), "")
	fmt.Fprintln(flag.CommandLine.Output(), "Standard grep options:")
	fmt.Fprintln(flag.CommandLine.Output(), "  -A N    Print N lines of trailing context")
	fmt.Fprintln(flag.CommandLine.Output(), "  -B N    Print N lines of leading context")
	fmt.Fprintln(flag.CommandLine.Output(), "  -C N    Print N lines of output context")
	fmt.Fprintln(flag.CommandLine.Output(), "  -c      Print only a count of matching lines")
	fmt.Fprintln(flag.CommandLine.Output(), "  -i      Ignore case distinctions")
	fmt.Fprintln(flag.CommandLine.Output(), "  -v      Invert the sense of matching")
	fmt.Fprintln(flag.CommandLine.Output(), "  -F      Interpret pattern as a fixed string")
	fmt.Fprintln(flag.CommandLine.Output(), "  -n      Print line numbers")
}

func openInput(filename string) (io.ReadCloser, error) {
	if filename == "" || filename == "-" {
		return os.Stdin, nil
	}
	return os.Open(filename)
}

func main() {
	// Distributed grep specific flags
	var (
		coordinatorAddr = flag.String("coordinator", "localhost:8080", "Coordinator address")
		timeout         = flag.Duration("timeout", 30*time.Second, "Request timeout")
	)

	// Standard grep flags
	var (
		aFlag      intFlag
		bFlag      intFlag
		cFlag      intFlag
		countOnly  bool
		ignoreCase bool
		invert     bool
		fixed      bool
		lineNumber bool
	)

	flag.Var(&aFlag, "A", "")
	flag.Var(&bFlag, "B", "")
	flag.Var(&cFlag, "C", "")
	flag.BoolVar(&countOnly, "c", false, "")
	flag.BoolVar(&ignoreCase, "i", false, "")
	flag.BoolVar(&invert, "v", false, "")
	flag.BoolVar(&fixed, "F", false, "")
	flag.BoolVar(&lineNumber, "n", false, "")
	flag.Usage = usage
	flag.Parse()

	if flag.NArg() < 1 {
		usage()
		os.Exit(2)
	}

	pattern := flag.Arg(0)
	filename := ""
	if flag.NArg() >= 2 {
		filename = flag.Arg(1)
	}

	if flag.NArg() > 2 {
		fmt.Fprintln(os.Stderr, "error: multiple files are not supported; provide a single FILE or use stdin")
		os.Exit(2)
	}

	// Parse context flags
	before := 0
	after := 0
	if cFlag.setFlag {
		if cFlag.value < 0 {
			fmt.Fprintln(os.Stderr, "error: -C expects a non-negative integer")
			os.Exit(2)
		}
		before = cFlag.value
		after = cFlag.value
	}
	if aFlag.setFlag {
		if aFlag.value < 0 {
			fmt.Fprintln(os.Stderr, "error: -A expects a non-negative integer")
			os.Exit(2)
		}
		after = aFlag.value
	}
	if bFlag.setFlag {
		if bFlag.value < 0 {
			fmt.Fprintln(os.Stderr, "error: -B expects a non-negative integer")
			os.Exit(2)
		}
		before = bFlag.value
	}

	// Read input
	r, err := openInput(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	var closer io.Closer
	if f, ok := r.(*os.File); ok && f.Fd() != os.Stdin.Fd() {
		closer = f
	}
	if closer != nil {
		defer closer.Close()
	}

	lines, err := grep.ReadLines(r)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	// Create distributed grep client
	client := distributed.NewClient(*coordinatorAddr, *timeout)

	// Prepare options
	options := grep.Options{
		Before:     before,
		After:      after,
		CountOnly:  countOnly,
		IgnoreCase: ignoreCase,
		Invert:     invert,
		Fixed:      fixed,
		LineNumber: lineNumber,
	}

	// Execute distributed grep
	result, err := client.Search(pattern, lines, options)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Distributed grep failed:", err)
		os.Exit(2)
	}

	// Print results
	if countOnly {
		fmt.Printf("%d\n", result.TotalMatchCount)
		if result.TotalMatchCount > 0 {
			os.Exit(0)
		}
		os.Exit(1)
	}

	prevIndex := -2
	withContext := before > 0 || after > 0
	for _, line := range result.OutputLines {
		if withContext && prevIndex >= 0 && line.Index-prevIndex > 1 {
			fmt.Println("--")
		}
		if lineNumber {
			sep := ":"
			if !line.IsMatch {
				sep = "-"
			}
			fmt.Printf("%d%s%s\n", line.Index+1, sep, line.Text)
		} else {
			fmt.Println(line.Text)
		}
		prevIndex = line.Index
	}

	if result.TotalMatchCount > 0 {
		os.Exit(0)
	}
	os.Exit(1)
}
