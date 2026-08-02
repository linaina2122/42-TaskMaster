package main

import (
	"fmt"
	"os"
	"net"
)

func main(){
	if(os.Geteuid() != 0) { 
		fmt.Println("Taskmaster is not executed as a root ")
		os.Exit(1)
	}
	
	con, err := net.Dial("unix", "/tmp/Taskmaster.sock")
	if(err != nil){
		fmt.Println("ERROR :", err)
		return
	}
	
	for {
		fmt.Print("TASKMASTER> ")
		var cmd string
		var processName string
		_, err := fmt.Scanln(&cmd)
		if (err != nil){
			continue
		}
		if(cmd != "Stop" && cmd != "status" && cmd != "start" && cmd != "restart" && cmd != "stop" &&  cmd != "help"){
			fmt.Print("COMMAND NOT FOUND\n")
			continue
		}
		if(cmd == "help"){
			fmt.Print("AVAILABLE COMMANDS : \n start\n stop\n restart\n status\n Stop\n ")
			continue
		}
		if (cmd == "stop" || cmd == "start" || cmd == "restart"){
			fmt.Print("ENTER PROCESS NAME :\n")	
			  fmt.Scanln(&processName)
		}
		cmd = cmd + " " + processName
		 _ , err = con.Write([]byte(cmd))
		if(err != nil) {
			fmt.Println("ERROR : ", err)
			
			continue
		}
		buf := make([]byte, 1024)
		n, err := con.Read(buf)
		if(err != nil){
			continue
		}
		result := string(buf[:n])
		fmt.Println(result)
	}
}
