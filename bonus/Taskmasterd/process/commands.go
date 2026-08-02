package process

import (
	"42-task-master/bonus"
	"42-task-master/bonus/Taskmasterd/structs"
	"strconv"
	"fmt"
	"log/syslog"
	"os"
	"os/exec"
	"syscall"
	"time"
)

func StopProcess(Process * structs.Subprocess, logger *syslog.Writer) string {
	message := ""
	signals := map[string]syscall.Signal{
    "SIGTERM": syscall.SIGTERM,
    "SIGKILL": syscall.SIGKILL,
    "SIGINT":  syscall.SIGINT,
    "SIGHUP":  syscall.SIGHUP,
    "SIGQUIT": syscall.SIGQUIT,
	}
if Process.Stat.Status == "STOPPED" {
    message += fmt.Sprintln("Process already stopped")
	logger.Info(fmt.Sprintln(time.Now().Format("2006-01-02 15:04:05  Process already stopped")))
    return message
}
     process, err := os.FindProcess(Process.Stat.Pid)
	if(err != nil){
		  message += fmt.Sprintln("ERROR:", err)
		  logger.Err(fmt.Sprintln(time.Now().Format("2006-01-02 15:04:05"), "ERROR:", err))
		  return message
	}

	sig_err:= process.Signal(signals[Process.Conf.Signal])
	if(sig_err != nil){
		message += fmt.Sprintln(time.Now().Format("2006-01-02 15:04:05"), "ERROR=======>", sig_err)
		logger.Err(fmt.Sprintln(time.Now().Format("2006-01-02 15:04:05"), "ERROR=======>", sig_err))
		return message
		
	} 
	time.Sleep((time.Duration(Process.Conf.Stopwaitsecs) * time.Second))
	check_sign := process.Signal(syscall.Signal(0))
	if(check_sign == nil) {
		 process.Signal(syscall.SIGKILL) 
	}
	Process.Stat.Status = "STOPPED"
	log_message("process stopped PID :  ", Process.Stat.Pid, logger)
	return fmt.Sprintln("process stopped PID :  ", Process.Stat.Pid)
}

func StartProcess(Process * structs.Subprocess, logger *syslog.Writer) string{
	kbUsag := Process.Conf.MaxCons * 1024 //convert it to kb
	command := fmt.Sprintf("ulimit -v %d; exec %s", kbUsag, Process.Conf.Command)
	message := "" 
   cmd := exec.Command("sh", "-c", command)
		cmd.Stdout = checkFiles(Process.Conf.Stdout)
		cmd.Stderr = checkFiles(Process.Conf.Stderr)
		cmd.Dir = Process.Conf.Dir
		cmd.Env = os.Environ() // start with the daemon's own environment (PATH, HOME, etc.) so the child can find and run programs normally
	for key, value := range Process.Conf.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", key, value))
	}
	umask, err := strconv.ParseInt(Process.Conf.Umask, 8, 64)
	if(err != nil){
		fmt.Println("ERROR WHILE CONVERTING TO INT", err)
			return  message
		}
		old_umask := syscall.Umask(int(umask))
		start_err:= cmd.Start()
		syscall.Umask(old_umask)
		if(start_err != nil) {
	      message += fmt.Sprintln("ERROR WHILE STARTING THE COMMAND :" , start_err)
		  logger.Err(fmt.Sprintln("ERROR WHILE STARTING THE COMMAND :" , start_err))
		  Process.Stat.Status = "FATAL"
		  return message
		}
		pid := cmd.Process.Pid
		message += fmt.Sprintln("Process with pid started : ",  pid)
		Process.Stat.Pid = pid
		goroutineStartProcess(Process, cmd, logger)
		Process.Stat.Status = "STARTING"
		log_message("process started PID :  ", Process.Stat.Pid, logger)
			go func() {
			time.Sleep(time.Duration(Process.Conf.Starttime) * time.Second)
		    if Process.Stat.Status == "STARTING" {
				Process.Stat.Status = "RUNNING"
			}
		}()
	return message
}

func RestartProcess(Process * structs.Subprocess, logger *syslog.Writer) string{
	message := ""
	Process.Stat.Status = "RESTARTING"
    message += fmt.Sprintln(StopProcess(Process, logger))
    message += StartProcess(Process, logger)
	log_message("process restarted PID :  ", Process.Stat.Pid, logger)
	return message
}

func Start_process_simple(Process * structs.Subprocess, logger *syslog.Writer) (*exec.Cmd, string){
	message := ""
	kbUsag := Process.Conf.MaxCons * 1024 //convert it to kb
	command := fmt.Sprintf("ulimit -v %d; exec %s", kbUsag, Process.Conf.Command)
	uId, gId, Err := bonus.GetIds()
	switch Err {
		case -2:
			os.Exit(1)
		case -1:
			return nil, ""
	}
	cmd := exec.Command("sh", "-c", command)
	cmd.Stdout = checkFiles(Process.Conf.Stdout)
	cmd.Stderr = checkFiles(Process.Conf.Stderr)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Credential: &syscall.Credential{
			Uid: uint32(uId),
			Gid: uint32(gId),
		},
	}
	cmd.Dir = Process.Conf.Dir
	cmd.Env = os.Environ()
	for key, value := range Process.Conf.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", key, value))
	}
	umask, err := strconv.ParseInt(Process.Conf.Umask, 8, 64)
	if(err != nil){
		fmt.Println("ERROR WHILE CONVERTING TO INT", err)
			return nil, message
		}
		old_umask := syscall.Umask(int(umask))
		start_err:= cmd.Start()
		syscall.Umask(old_umask)
		if(start_err != nil) {
	       message +=  fmt.Sprintln("ERROR WHILE STARTING THE COMMAND :" , start_err)
		   logger.Err(fmt.Sprintf("ERROR WHILE STARTING THE COMMAND: %v", start_err))
			return nil, message
		}
		pid := cmd.Process.Pid
		Process.Stat.Pid = pid
		Process.Stat.Status = "STARTING"
	 	log_message("process started PID :  ", Process.Stat.Pid, logger)
		go func() {
			// wait in the background for the configured "starttime" duration,
		   // without blocking the rest of the program while we wait
			time.Sleep(time.Duration(Process.Conf.Starttime) * time.Second)
			// only mark it RUNNING if it's still STARTING (i.e. it didn't crash/exit
		   // in the meantime — if it had, Status would already be FAILED/FINISHED)
		    if Process.Stat.Status == "STARTING" {
				Process.Stat.Status = "RUNNING"
			}
		}()
		return cmd, message
}