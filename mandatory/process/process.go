package process

import (
	"42-task-master/mandatory/structs"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

func CreateChildProcess(master * structs.Taskmaster, config structs.Config) {
    for name, process := range config.Programs {
		current_process := process
		if(process.Autostart == true) {
			for i := 0; i < process.Numprocs; i++ {
				parts := strings.Fields(process.Command)
				cmd := exec.Command(parts[0], parts[1:]...)
				cmd.Stdout = checkFiles(process.Stdout)
				cmd.Stderr = checkFiles(process.Stderr)
				cmd.Dir = process.Dir
				umask, err := strconv.ParseInt(process.Umask, 8, 64)
				if(err != nil){
					fmt.Println("ERROR WHILE CONVERTING TO INT", err)
					continue
				}
				old_umask := syscall.Umask(int(umask))
				cmd.Env = os.Environ()
				for key, value := range process.Env {
					cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", key, value))
				}
				start_err:= cmd.Start()
				syscall.Umask(old_umask)
				if(start_err != nil) {
					fmt.Println("ERROR WHILE STARTING THE COMMAND :" , start_err)
					os.Exit(1)
				}
				pid := cmd.Process.Pid
				fmt.Println("Process with pid started : ",  pid)
				log_message("Process with pid started :", pid)
				subros := &structs.Subprocess{}
				state := &structs.ProcessState{}
				subros.Stopchan = make(chan bool, 1)
				subros.Conf = &current_process
				state.Pid = pid
		state.Process_name = name
		if (i >= 1) {
			state.Process_name = name + ":" + strconv.Itoa(i+1)
		}
		state.Status = "RUNNING"
		subros.Stat = state
		master.ChildProcess = append(master.ChildProcess, subros)
		goroutineProcess(subros, cmd)
		 }
		} else {
			subros := &structs.Subprocess{}
			state := &structs.ProcessState{}
			subros.Conf = &process
			state.Process_name = name
			state.Status = "STOPPED"
			subros.Stat = state
			master.ChildProcess = append(master.ChildProcess, subros)
		}
	}
}

