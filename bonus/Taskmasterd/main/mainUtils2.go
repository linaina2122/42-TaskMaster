package main

import (
	"42-task-master/bonus/Taskmasterd/process"
	"42-task-master/bonus/Taskmasterd/structs"
	"log/syslog"
	"strconv"
	"strings"
)

func get_process_index( target *structs.Subprocess, master *structs.Taskmaster) int{
	for i := 0; i < len(master.ChildProcess); i++{
		if(target.Stat.Process_name == master.ChildProcess[i].Stat.Process_name){
			return i
		}
	}
	return -1
}

func get_process_by_name(name string, master *structs.Taskmaster) *structs.Subprocess {
	for _, sub := range master.ChildProcess {
    if sub.Stat.Process_name == name {
		return(sub)
	}
}
return (nil)
}


func addAction(newConf *structs.Config, master *structs.Taskmaster, name string, logger *syslog.Writer) {
	for i := 0; i < newConf.Programs[name].Numprocs; i++ {
		subpros := &structs.Subprocess{}
	subpros.Stopchan = make(chan bool, 1)
	state := &structs.ProcessState{}
	proces := newConf.Programs[name]
	state.Process_name = name
	subpros.Conf = &proces
	state.Status = "STOPPED"
	state.Process_name = name
	if (i >= 1) {
		state.Process_name = name + ":" + strconv.Itoa(i+1)
	}
	  subpros.Stat = state
	   process.StartProcess((subpros), logger)
		master.ChildProcess = append(master.ChildProcess, subpros)
	}
}

func DeleteReplicas(sub *structs.Subprocess, master *structs.Taskmaster) {
	base := sub.Stat.Process_name

	filtered := master.ChildProcess[:0]
	for _, child := range master.ChildProcess {
	if child.Stat.Process_name != base && !strings.HasPrefix(child.Stat.Process_name, base+":") {
    filtered = append(filtered, child)
	}
	master.ChildProcess = filtered
}
}