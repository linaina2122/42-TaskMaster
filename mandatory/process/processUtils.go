package process

import (
	"os"
	"io"
"42-task-master/mandatory/structs"
"os/exec"
"fmt"
"syscall"
"time"

)

func start_retry(subros *structs.Subprocess, status string ) bool {
	if status == "always" {
    for {
        cmd := Start_process_simple(subros)
        if cmd == nil {
			time.Sleep(1 * time.Second) // wait before restarting the process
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
            return false
        case <-done: //process finish by itself, restart the process
		time.Sleep(1 * time.Second)
        }
    }
} else if(status == "unexpected") {
			for i:= 0; i < subros.Conf.Startretries; i++ {
				Start_process_simple(subros)
				time.Sleep(time.Duration(subros.Conf.Starttime) * time.Second)
				process, err := os.FindProcess(subros.Stat.Pid) // find process by pid
				if(err != nil){
					fmt.Println("ERROR: ", err)
				}
				sig_err := process.Signal(syscall.Signal(0)) // it doesn't send a signal , only checks if the process is alive 
				if(sig_err == nil){
					return true
				}
			}
		}
	return false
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
		fmt.Println("ERROR: ", err)
		os.Exit(1)
	}
	return(f_file)
}

func RestartChecks(subros *structs.Subprocess, exitcode int) {
	if (subros.Conf.Restart == "always") {
		subros.Stat.Status = "RESTART"
		for {
			start_retry(subros, "always")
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
			if(start_retry(subros, "unexpected")){
				fmt.Println("Process with Pid ", subros.Stat.Pid, "Started successfully")
				} else {
					subros.Stat.Status = "FATAL"
					fmt.Print("Process couldn't starting after ", subros.Conf.Startretries, " times")
			}
		}
		} else if(subros.Conf.Restart == "never") {
			return 
	}
}


func goroutineProcess(subros *structs.Subprocess, cmd *exec.Cmd) {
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
                 if !start_retry(subros, "always") { 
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
            if !start_retry(subros, "unexpected") {
                subros.Stat.Status = "FATAL"
            }
        }
    }
}()
}


