package process

import (
	"fmt"
	"log/syslog"
	"os"
	"time"
)

var file *os.File

func log_file() *os.File {
	if(file == nil){
	 log_file, _ := os.OpenFile("TaskMaster.log", os.O_CREATE | os.O_APPEND | os.O_WRONLY, 0644)

	 file = log_file
	}
	 return file
}




func log_message(message string, id int, logger *syslog.Writer) {
	file := log_file()
	fmt.Fprintf(file, "[%s] %s %d\n", time.Now().Format("2006-01-02 15:04:05"), message, id)
	logger.Info(fmt.Sprintln(time.Now().Format("2006-01-02 15:04:05"), message, id))
}