package main

import (
	"42-task-master/bonus/Taskmasterd/parsing"
	"42-task-master/bonus/Taskmasterd/process"
	"42-task-master/bonus/Taskmasterd/structs"
	"fmt"
	"log/syslog"
	"os"
	"reflect"
	"strings"
	"time"
	"net"
)

func checkCommands(cmd string, master *structs.Taskmaster, logger *syslog.Writer, conn net.Conn) string {
	res := strings.Split(cmd, " ")
	cmd = res[0]
	processName := res[1]
    message := ""

	if(cmd == "start"){

		if(get_process_by_name(processName, master) == nil) {
			message += fmt.Sprintln("PROCESS NOT FOUND")
			return message
			
		}
		message += process.StartProcess(get_process_by_name(processName, master), logger)
	}
	if(cmd == "stop"){

		if(get_process_by_name(processName, master) == nil) {
			message += fmt.Sprintln("PROCESS NOT FOUND")
			return message
		}
		message += process.StopProcess(get_process_by_name(processName, master), logger)
	}
	if(cmd == "restart"){
		if(get_process_by_name(processName, master) == nil) {
			message += fmt.Sprintln("PROCESS NOT FOUND")
			return message
			
		}
		message += process.RestartProcess(get_process_by_name(processName, master), logger)
	}
	if(cmd == "Stop") {
		os.Exit(0)
	}
if(cmd == "status"){
    for _, sub := range master.ChildProcess {
        message +=  fmt.Sprintf("%s: %s (PID: %d)\n, ", sub.Stat.Process_name, sub.Stat.Status, sub.Stat.Pid)

    }
	return (message)
}
return (message)
}

func config_compare(old_conf *structs.Config, config_file string) map[string]string { 
    different_catch := make(map[string]string) //create a slice dynamically allocated size
    new_conf := parsing.Parsing(config_file)
    for name, process := range new_conf.Programs {
        _, exists := old_conf.Programs[name]
        if !exists {
            different_catch[name] = "added"
        } else if !reflect.DeepEqual(process, old_conf.Programs[name]) {
            different_catch[name] = "changed"
        }
    }
    
    for name := range old_conf.Programs {
        _, exists := new_conf.Programs[name]
        if !exists {
            different_catch[name] = "removed"
        }
    }
	fmt.Println("different :",different_catch)
    return different_catch
}

func sighup_handler(conf *structs.Config, master *structs.Taskmaster, config_file string, logger *syslog.Writer){
	diff := config_compare(conf, config_file)
	newConf := parsing.Parsing(config_file)
	for name, action := range diff {
		if(action == "added"){
			addAction(&newConf, master, name, logger)
		}
		if action == "removed" {
			for _, sub := range master.ChildProcess {
				if sub.Stat.Process_name == name {
             sub.Stopchan <- true
            process.StopProcess(sub, logger)
			time.Sleep( time.Duration(2))
            DeleteReplicas(sub, master)
            break
        }
	}
    }
	if action == "changed" {
    for _, sub := range master.ChildProcess {
        if sub.Stat.Process_name == name || 
           strings.HasPrefix(sub.Stat.Process_name, name+":") {
            sub.Stopchan <- true
            process.StopProcess(sub, logger)
        }
    }
	 for _, sub := range master.ChildProcess {
        if sub.Stat.Process_name == name {
            DeleteReplicas(sub, master)
            break
        }
    }
    addAction(&newConf, master, name, logger)
}
	}
	*conf = newConf
}

