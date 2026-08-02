package main

import (
	"42-task-master/mandatory/parsing"
	"42-task-master/mandatory/process"
	"42-task-master/mandatory/structs"
	"fmt"
	"os"
	"reflect"
	"time"
	"strings"
	
)

 

func checkCommands(cmd string, master *structs.Taskmaster){
	res := strings.Split(cmd, " ")
	cmd = res[0]
	processName := res[1]
	if(cmd == "start"){

		if(get_process_by_name(processName, master) == nil) {
			fmt.Println("PROCESS NOT FOUND")
			return 
		}
		process.StartProcess(get_process_by_name(processName, master))
	}
	if(cmd == "stop"){
		_, err := fmt.Scanln(&processName)
		if(err != nil){
			fmt.Println("ERROR WHILE SCANNING THE ARG")
		}
		if(get_process_by_name(processName, master) == nil) {
			fmt.Println("PROCESS NOT FOUND")
			return
		}
		process.StopProcess(get_process_by_name(processName, master))
	}
	if(cmd == "restart"){
		if(get_process_by_name(processName, master) == nil) {
			fmt.Println("PROCESS NOT FOUND")
			return
		}
		process.RestartProcess(get_process_by_name(processName, master))
	}
	if(cmd == "Stop") {
		for _, sub := range master.ChildProcess {
			process.StopProcess(sub)
		}
		os.Exit(0)
	}
if(cmd == "status"){
    for _, sub := range master.ChildProcess {
        fmt.Printf("%s: %s (PID: %d)\n", sub.Stat.Process_name, sub.Stat.Status, sub.Stat.Pid)
    }
}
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

func sighup_handler(conf *structs.Config, master *structs.Taskmaster, config_file string){
	diff := config_compare(conf, config_file)
	newConf := parsing.Parsing(config_file)
	for name, action := range diff {
		if(action == "added"){
			addAction(&newConf, master, name)
		}
		if action == "removed" {
			for _, sub := range master.ChildProcess {
				if sub.Stat.Process_name == name {
             sub.Stopchan <- true
            process.StopProcess(sub)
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
            process.StopProcess(sub)
        }
    }
	 for _, sub := range master.ChildProcess {
        if sub.Stat.Process_name == name {
            DeleteReplicas(sub, master)
            break
        }
    }
    addAction(&newConf, master, name)
}
	}
	*conf = newConf
}

