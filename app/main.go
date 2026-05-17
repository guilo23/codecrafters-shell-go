package main

import (
	"fmt"
	"bufio"
	"os"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("$ ")
	for{
		

		command,err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading command:", err)
			os.Exit(1)
		}
		if command == "exit\n" {
			fmt.Println("Exiting...")
			os.Exit(0)
		}
		fmt.Println(command[:len(command)-1] +": command not found")
	}
}
