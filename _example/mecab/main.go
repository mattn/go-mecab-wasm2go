// mecab reads lines from the standard input and writes their analysis, like
// the mecab command.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/mattn/go-mecab-wasm2go"
)

func main() {
	dicdir := flag.String("d", "", "dictionary `directory`")
	format := flag.String("O", "", "output format `type` (wakati, yomi, ...)")
	flag.Parse()

	args := map[string]string{}
	if *dicdir != "" {
		args["dicdir"] = *dicdir
	}
	if *format != "" {
		args["output-format-type"] = *format
	}
	tagger, err := mecab.New(args)
	if err != nil {
		log.Fatal(err)
	}
	defer tagger.Destroy()

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(nil, 1<<24)
	for in.Scan() {
		s, err := tagger.Parse(in.Text())
		if err != nil {
			log.Fatal(err)
		}
		fmt.Fprint(out, s)
	}
	if err := in.Err(); err != nil {
		log.Fatal(err)
	}
}
