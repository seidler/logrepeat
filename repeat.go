package main

// #include <stdio.h>
// #include <stdlib.h>
//
// static int shell (const char *cmd)
// {
// return system (cmd);
// }
import "C"

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func usage() {
	fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [-p seconds] [-l loops] command\n", os.Args[0])
	flag.PrintDefaults()
}

func main() {
	var loops int
	var pause int
	flag.Usage = usage
	flag.IntVar(&loops, "l", 1, "number of loops")
	flag.IntVar(&pause, "p", 1, "pause between calls")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		flag.Usage()
		return
	}

	for i := 1; i <= loops; i++ {
		befehl := C.CString (strings.Join (args, " "))
		log.Printf ("| %d / %d :", i, loops)
		C.shell (befehl)
		time.Sleep(time.Second * time.Duration(pause))
	} // for

}
