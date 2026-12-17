// Command nvmanage inspects and steers the Nintendo Video rotation in a data directory.
//
//	nvmanage -dir DIR [-key FILE] status
//	nvmanage -dir DIR [-key FILE] rotate [TASK]
//	nvmanage -dir DIR [-key FILE] set TASK FILE
//	nvmanage -dir DIR [-key FILE] verify TASK
//
// Downloading the episode archive is still done by the Python manage.py fetch.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"wwfc/nintendovideo"
)

func main() {
	dir := flag.String("dir", ".", "data directory (content/, assets/, cache/, state.json)")
	keyFile := flag.String("key", "", "BOSS key file (default: boss.key in the data directory)")
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: nvmanage -dir DIR [-key FILE] status | rotate [TASK] | set TASK FILE | verify TASK")
		os.Exit(2)
	}
	if *keyFile == "" {
		*keyFile = filepath.Join(*dir, "boss.key")
	}
	lib, err := nintendovideo.NewLibrary(*dir, *keyFile)
	if err != nil {
		fatal(err)
	}

	switch args[0] {
	case "status":
		for _, line := range lib.Status() {
			fmt.Println(line)
		}
	case "rotate":
		task := ""
		if len(args) > 1 {
			task = args[1]
		}
		fatal(lib.Rotate(task))
		for _, line := range lib.Status() {
			fmt.Println(line)
		}
	case "set":
		if len(args) != 3 {
			fatal(fmt.Errorf("set needs a task and a file name"))
		}
		fatal(lib.Set(args[1], args[2]))
	case "verify":
		if len(args) != 2 {
			fatal(fmt.Errorf("verify needs a task"))
		}
		desc, err := lib.Verify(args[1])
		fatal(err)
		fmt.Println(desc)
	default:
		fatal(fmt.Errorf("unknown command %q", args[0]))
	}
}

func fatal(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "nvmanage:", err)
		os.Exit(1)
	}
}
