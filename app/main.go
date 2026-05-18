package main

import (
	"fmt"
	"bufio"
	"os"
	"os/exec"
	"strings"
)
var _ = fmt.Print

func main() {

	builting := map[string]bool{
	"echo": true,
	"type": true,
	"exit": true,
}
	reader := bufio.NewReader(os.Stdin)
	for{
		fmt.Print("$ ")

		command,err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading command:", err)
			os.Exit(1)
		}
		command = strings.TrimSpace(command)
		if command == "exit" {
			os.Exit(0)
		} else if strings.HasPrefix(command, "echo ") {
			fmt.Println(command[5:])
		} else if strings.HasPrefix(command,"type ") {
			arg := strings.TrimSpace(command[5:])
				if  builting[arg] {
					fmt.Println(arg + " is a shell builtin")
				}else if path,_ := exec.LookPath(arg); path != "" {
					fmt.Println(arg + " is " + path)
				}else{
					fmt.Println(arg + ": not found")
				}
			} else if len(strings.Fields(command)) > 0{
			args := strings.Fields(command)
			fmt.Printf("Program was passed %d args (including program name). \n", len(args))
				for arg := range args{
					if arg == 0 {
						fmt.Printf("Arg #%d (program name): %s\n", arg, args[arg])
					} else {	
					fmt.Printf("Arg #%d: %s\n", arg, args[arg])
				}
			}
			} else {
				fmt.Println(command + ": command not found")
		}
	}
}
