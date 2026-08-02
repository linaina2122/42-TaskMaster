package process

import (
	"42-task-master/bonus/Taskmasterd/structs"
	"fmt"
	"io"
	"log/syslog"
	"os"
	"os/exec"
	"syscall"
	"time"
)

func start_retry(subros *structs.Subprocess, status string, logger *syslog.Writer) (bool, string) {
	message := ""
	if status == "always" {
		for {
			cmd, message := Start_process_simple(subros, logger)
        if cmd == nil {
			 time.Sleep(1 * time.Second)
            continue
        }
        done := make(chan struct{})
        go func() {
            cmd.Wait()
            close(done)
        }()
        select { //selects wait on 2 operation at the same time
			case <-subros.Stopchan:  //sighup is trigirred
            cmd.Process.Kill()
            return false, message
        case <-done: //process finish by itself, restart the process
		time.Sleep(1 * time.Second)
        }
    }
} else if(status == "unexpected") {
			for i:= 0; i < subros.Conf.Startretries; i++ {
				 Start_process_simple(subros, logger)
				time.Sleep(time.Duration(subros.Conf.Starttime) * time.Second)
				process, err := os.FindProcess(subros.Stat.Pid) // find process by pid
				if(err != nil){
					message += fmt.Sprintln("ERROR=== ", err)
					logger.Err(fmt.Sprintln("ERROR=== ", err))
				}
				sig_err := process.Signal(syscall.Signal(0)) // it doesn't send a signal , only checks if the process is alive 
				if(sig_err == nil){
					return true, message
				}
			}
		}
	return false, message
}

func checkFiles(file string) io.Writer {       
	switch file {
	case "NONE":
		return (nil)
	case "stdout":
		return(os.Stdout)
	case "stderr":
		return(os.Stderr)
	}
	f_file, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_APPEND , 0644)
	if(err != nil){
		fmt.Println("ERROR ======> ", err)
		os.Exit(1)
	}
	return(f_file)
}

func RestartChecks(subros *structs.Subprocess, exitcode int, logger *syslog.Writer) string{
	message := ""
	if (subros.Conf.Restart == "always") {
		subros.Stat.Status = "RESTART"
		for {
			start_retry(subros, "always", logger)
		}
	} else if (subros.Conf.Restart == "unexpected") {
		expected := false
		for _, code := range subros.Conf.Exit {
			if exitcode == code {
				expected = true
				break
			}
		}
		if !expected {
			subros.Stat.Status = "STOPPED"
			f , message := start_retry(subros, "unexpected", logger)
			if(f){
				fmt.Println("Process with Pid ", subros.Stat.Pid, "Started successfully")
				logger.Info(fmt.Sprintln("Process with Pid ", subros.Stat.Pid, "Started successfully"))
				} else {
					subros.Stat.Status = "FATAL"
					message += fmt.Sprintln("Process couldn't starting after ", subros.Conf.Startretries, " times")
					logger.Err(fmt.Sprintln("Process couldn't starting after ", subros.Conf.Startretries, " times"))

			}
		}
		} else if(subros.Conf.Restart == "never") {
			return message
	}
	return message
}


func goroutineProcess(subros *structs.Subprocess, cmd *exec.Cmd, logger *syslog.Writer) {
	go func(){
    wait_err := cmd.Wait() //wait till process finish execution 
    subros.Stat.Status = "FINISHED"
    exitcode := 0
    if wait_err != nil {
      if exitErr, ok := wait_err.(*exec.ExitError); ok {
    subros.Stat.Status = "FATAL"
    exitcode = exitErr.ExitCode()
	  }
    }
    if subros.Conf.Restart == "always" {
        for {
            select { //blocks intil one of it's statements runs 
            case <-subros.Stopchan: //if chain contains something 
                return
            default:
				f , _ := start_retry(subros, "always", logger)
                 if !f { 
					return  
                 }
            }
        }
    } else if subros.Conf.Restart == "unexpected" {
        expected := false
        for _, code := range subros.Conf.Exit {
            if exitcode == code {
                expected = true
                break
            }
        }
        if !expected {
            subros.Stat.Status = "STOPPED"
            f , _ := start_retry(subros, "unexpected", logger)
                 if !f { 
					return  
				}
        }
    }
}()
}


