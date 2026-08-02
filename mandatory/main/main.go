package main

import (
	"42-task-master/mandatory/parsing"
	"42-task-master/mandatory/process"
	"42-task-master/mandatory/structs"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	
	"errors"
	"io"
)

func main(){
	args := os.Args
	if(len(args) < 2){
		fmt.Println("CONFIG FILE NOT FOUND")
		os.Exit(1)
	}

	master := &structs.Taskmaster{}
	config := parsing.Parsing(os.Args[1])
	process.CreateChildProcess(master, config)

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	go func() {
		for {
			sig := <-ch

			if sig == syscall.SIGINT {
				for i := 0; i < len(master.ChildProcess); i++ {
					process.StopProcess(master.ChildProcess[i])
				}
				fmt.Println("SIGINT PRESSED BY USER")
				os.Exit(0)
			}

			if sig == syscall.SIGTERM {
				for i := 0; i < len(master.ChildProcess); i++ {
					process.StopProcess(master.ChildProcess[i])
				}
				fmt.Println("SIGTERM PRESSED BY OS")
				os.Exit(0)
			}

			if sig == syscall.SIGHUP {
				sighup_handler(&config, master, os.Args[1])
			}
		}
	}()

for {
	fmt.Print("TASKMASTER> ")
	var cmd string
	var processName string

	_, err := fmt.Scanln(&cmd)
	if err != nil {
		if errors.Is(err, io.EOF) {
			fmt.Println("\nExiting taskmaster shell.")
			for i := 0; i < len(master.ChildProcess); i++ {
				process.StopProcess(master.ChildProcess[i])
			}
			os.Exit(0)
		}
		continue
	}

	if cmd != "status" && cmd != "start" && cmd != "restart" && cmd != "stop" && cmd != "Stop" {
		fmt.Print("COMMAND NOT FOUND\n")
		continue
	}

	if cmd == "stop" || cmd == "start" || cmd == "restart" {
		fmt.Println("ENTER PROCESS NAME :")
		fmt.Scanln(&processName)
	
	}
	cmd = cmd + " " + processName
	checkCommands(cmd, master)
}
}
