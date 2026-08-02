package process

import (
	"42-task-master/bonus"
	"42-task-master/bonus/Taskmasterd/structs"
	"fmt"
	"log/syslog"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

func CreateChildProcess(master *structs.Taskmaster, config structs.Config, logger *syslog.Writer) string {
	message := ""
	uId, gId, Err := bonus.GetIds()
	switch Err {
	case -2:
		os.Exit(1)
	case -1:
		return ""
	}
	for name, process := range config.Programs {
		current_process := process
		if process.Autostart == true {
			for i := 0; i < process.Numprocs; i++ {
				parts := strings.Fields(process.Command)
				cmd := exec.Command(parts[0], parts[1:]...)
				cmd.Stdout = checkFiles(process.Stdout)
				cmd.Stderr = checkFiles(process.Stderr)
				cmd.Dir = process.Dir
				mask_int, err := strconv.ParseInt(process.Umask, 8, 64)
				if err != nil {
					message += fmt.Sprintln("error while converting to int")
				}
				old_umask := syscall.Umask(int(mask_int))
				cmd.Env = os.Environ()
				for key, value := range process.Env {
					cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", key, value))
				}
			cmd.SysProcAttr = &syscall.SysProcAttr{ // Drop privileges: force this subprocess to run as a highly restricted user (e.g., 'nobody')
				Credential: &syscall.Credential{
					Uid: uint32(uId),
					Gid: uint32(gId),
				},
			}
				start_err := cmd.Start()
				if start_err != nil {
					message += fmt.Sprintln("ERROR WHILE STARTING THE COMMAND :", start_err)
					os.Exit(1)
				}
				pid := cmd.Process.Pid
				message += fmt.Sprintln("Process with pid started : ", pid)
				syscall.Umask(old_umask)
				subros := &structs.Subprocess{}
				state := &structs.ProcessState{}
				subros.Stopchan = make(chan bool, 1)
				subros.Conf = &current_process
				state.Pid = pid
				state.Process_name = name
				if i >= 1 {
					state.Process_name = name + ":" + strconv.Itoa(i+1)
				}
				state.Status = "RUNNING"
				subros.Stat = state
				master.ChildProcess = append(master.ChildProcess, subros)
				goroutineProcess(subros, cmd, logger)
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
	return message
}
