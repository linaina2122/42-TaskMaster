package process

import (
	"42-task-master/mandatory/structs"
	"os/exec"
	
)


func goroutineStartProcess( Process * structs.Subprocess,cmd  *exec.Cmd) {
		go func(){
    wait_err := cmd.Wait()
    Process.Stat.Status = "FINISHED"
    exitcode := 0
     if wait_err != nil {
      if exitErr, ok := wait_err.(*exec.ExitError); ok {
        Process.Stat.Status = "FATAL"
    exitcode = exitErr.ExitCode()
	  }
    }
    if Process.Conf.Restart == "always" {
        for {
            start_retry(Process, "always")
        }
    } else if Process.Conf.Restart == "unexpected" {
        expected := false
        for _, code := range Process.Conf.Exit {
            if exitcode == code {
                expected = true
                break
            }
        }
        if !expected {
            if !start_retry(Process, "unexpected") {
                Process.Stat.Status = "FATAL"
            }
        }
    }
}() 
}