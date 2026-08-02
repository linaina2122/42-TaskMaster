package bonus

import (
	"os/user"
	"fmt"
	"strconv"
	"log/syslog"
)

func GetIds() (uint64, uint64, int) {

	usr, err := user.Lookup("nobody")
	if(err != nil) {
		fmt.Println("ERROR : USER NOT FOUND")
		return 0, 0, -2
	}
	uId, err := strconv.ParseUint(usr.Uid, 10, 64)
	if(err != nil) {
		fmt.Println("ERROR WILE PARSING TO UINT :", err)
		return 0, 0, -1
	}
	gId, err := strconv.ParseUint(usr.Gid, 10, 64)
	if(err != nil) {
		fmt.Println("ERROR WILE PARSING TO UINT :", err)
		return 0, 0, -1
	}
	return uId, gId, 0
}

func SysLog() *syslog.Writer{
	log , err := syslog.Dial("tcp", "localhost:514", syslog.LOG_INFO | syslog.LOG_DAEMON, "")
	if(err != nil){
		fmt.Println("ERROR", err)
	}
	return log 
}