package main

import (
	"flag"
	"fmt"
	"os"
)


func main()  {
	target := flag.String("target", "", "Target file or directory to parse")
	flag.Parse()

	if *target == "" {
		fmt.Fprintln(os.Stderr, "Error: please provide a valid target.")
		flag.Usage()

		os.Exit(1)
	}

	RunProcessingParseTask(target)

	fmt.Println("Target provided:", *target)
	fmt.Println("End.")
}
