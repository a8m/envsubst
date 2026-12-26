// envsubst command line tool
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"

	"github.com/a8m/envsubst/parse"
)

var (
	variables bool
	input     = flag.String("i", "", "")
	output    = flag.String("o", "", "")
	noDigit   = flag.Bool("no-digit", false, "")
	noUnset   = flag.Bool("no-unset", false, "")
	noEmpty   = flag.Bool("no-empty", false, "")
	failFast  = flag.Bool("fail-fast", false, "")
)

var usage = `Usage: envsubst [options...] <input>
       envsubst -v SHELL-FORMAT
Options:
  -v, --variables  Print variable names in SHELL-FORMAT, ignoring stdin.
  -i         Specify file input, otherwise use last argument as input file.
             If no input file is specified, read from stdin.
  -o         Specify file output. If none is specified, write to stdout.
  -no-digit  Do not replace variables starting with a digit. e.g. $1 and ${1}
  -no-unset  Fail if a variable is not set.
  -no-empty  Fail if a variable is set but empty.
  -fail-fast Fail on first error otherwise display all failures if restrictions are set.
`

// Like gettext, list only simple $NAME and ${NAME} references.
var reference = regexp.MustCompile(`\$(?:\{([A-Za-z_][A-Za-z0-9_]*)\}|([A-Za-z_][A-Za-z0-9_]*))`)

func listVariables(w io.Writer, format string) error {
	for _, match := range reference.FindAllStringSubmatch(format, -1) {
		if _, err := fmt.Fprintln(w, match[1]+match[2]); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	flag.BoolVar(&variables, "v", false, "")
	flag.BoolVar(&variables, "variables", false, "")
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, usage)
	}
	flag.Parse()
	if variables {
		if flag.NArg() != 1 {
			usageAndExit("Expected exactly one SHELL-FORMAT argument.")
		}
		if err := listVariables(os.Stdout, flag.Arg(0)); err != nil {
			errorAndExit(err)
		}
		return
	}
	var reader *bufio.Reader
	if *input != "" {
		file, err := os.Open(*input)
		if err != nil {
			usageAndExit(fmt.Sprintf("Error to open file input: %s.", *input))
		}
		defer file.Close()
		reader = bufio.NewReader(file)
	} else {
		stat, err := os.Stdin.Stat()
		if err != nil || (stat.Mode()&os.ModeCharDevice) != 0 {
			usageAndExit("")
		}
		reader = bufio.NewReader(os.Stdin)
	}
	// Collect input data.
	var data string
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				data += line
				break
			}
			usageAndExit("Failed to read input.")
		}
		data += line
	}
	var (
		err  error
		file *os.File
	)
	if *output != "" {
		file, err = os.Create(*output)
		if err != nil {
			usageAndExit("Error to create the wanted output file.")
		}
	} else {
		file = os.Stdout
	}
	// Parse input string
	parserMode := parse.AllErrors
	if *failFast {
		parserMode = parse.Quick
	}
	restrictions := &parse.Restrictions{NoUnset: *noUnset, NoEmpty: *noEmpty, NoDigit: *noDigit}
	result, err := (&parse.Parser{Name: "string", Env: os.Environ(), Restrict: restrictions, Mode: parserMode}).Parse(data)
	if err != nil {
		errorAndExit(err)
	}
	if _, err := file.WriteString(result); err != nil {
		filename := *output
		if filename == "" {
			filename = "STDOUT"
		}
		usageAndExit(fmt.Sprintf("Error writing output to: %s.", filename))
	}
}

func usageAndExit(msg string) {
	if msg != "" {
		fmt.Fprint(os.Stderr, msg)
		fmt.Fprintf(os.Stderr, "\n\n")
	}
	flag.Usage()
	fmt.Fprintf(os.Stderr, "\n")
	os.Exit(1)
}

func errorAndExit(e error) {
	fmt.Fprintf(os.Stderr, "%v\n\n", e.Error())
	os.Exit(1)
}
