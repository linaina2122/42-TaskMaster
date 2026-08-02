package main

import (
	"42-task-master/bonus"
	"42-task-master/bonus/Taskmasterd/parsing"
	"42-task-master/bonus/Taskmasterd/process"
	"42-task-master/bonus/Taskmasterd/structs"
	"fmt"
	"log/syslog"
	"net"
	"os"
	"os/signal"
	"syscall"
)
func receiver(con net.Conn, master *structs.Taskmaster, logger *syslog.Writer) {
	buf := make([]byte, 1024) //this part need to be understood 
	for{
		n, err := con.Read(buf)
		if(err != nil) {
			break
		}
		command := string(buf[:n])
		 result := checkCommands(command, master, logger, con)
		 fmt.Println(result)
		n, Err := con.Write([]byte(result))
		if(Err != nil) {
			fmt.Println("ERROR :", err)
			fmt.Println("h")
			break;
		}
	}
}

func connexionHandler(master *structs.Taskmaster, logger *syslog.Writer) {
	socketFile := "/tmp/Taskmaster.sock"
	os.RemoveAll(socketFile)
	l, err := net.Listen("unix", socketFile)
	if(err != nil) {
		fmt.Println("ERROR :", err)
	}
	for{
		con, err := l.Accept()
		if(err != nil) {
			fmt.Println("ERROR : ", err)
			continue
		}
		go  receiver(con, master, logger)

	}
}



func main(){
	args := os.Args
	if(len(args) < 2){
		fmt.Println("CONFIG FILE NOT FOUND")
		os.Exit(1)
	}
	if(os.Geteuid() != 0) { 
		fmt.Println("Taskmaster is not executed as a root ")
		os.Exit(1)
	}
	logger := bonus.SysLog() 
	logger.Info("hello from task master")
	master := &structs.Taskmaster{}
	config := parsing.Parsing(os.Args[1])
	process.CreateChildProcess(master, config, logger)
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	go connexionHandler(master, logger)
	go func (){
		for sig := range ch {
		if(sig == syscall.SIGINT){
			for i:= 0; i < len(master.ChildProcess); i++ {
				process.StopProcess(master.ChildProcess[i], logger)
			}
			fmt.Println("SIGNINT PRESSED BY USER")
			os.Exit(0)
		}
		if(sig == syscall.SIGTERM){
			for i:= 0; i < len(master.ChildProcess); i++ {
				process.StopProcess(master.ChildProcess[i], logger)
			}
			fmt.Println("SIGTERM PRESSED BY OS")
			os.Exit(0)
		}
	    if(sig == syscall.SIGHUP){
			sighup_handler(&config, master, os.Args[1], logger)
		}
	}
	}()
	select {}
}
