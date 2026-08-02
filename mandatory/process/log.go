package process

import (
	"time"
	"fmt"
	"os" 
)

var file *os.File

func log_file() *os.File {
	if(file == nil){
	 log_file, err := os.OpenFile("TaskMaster.log", os.O_CREATE | os.O_APPEND | os.O_WRONLY, 0644)
	 if(err != nil){
		fmt.Println("ERROR WHILE OPPENING LOGFILE :", err)
	 }
	 file = log_file
	}
	 return file
}




func log_message(message string, id int) {
	file := log_file()
	fmt.Fprintf(file, "[%s] %s %d\n", time.Now().Format("2006-01-02 15:04:05"), message, id)
}