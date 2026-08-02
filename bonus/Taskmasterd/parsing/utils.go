package parsing
import (	
"fmt"
"os"
"os/exec"
 "strconv"
 "42-task-master/bonus/Taskmasterd/structs"
 "strings"
 "path/filepath"
)


func setdefault(config *structs.ConfigPars) {
	if(config.Numprocs <= 0){
		config.Numprocs = 1
	}
	if(config.Startretries < 0){
		config.Startretries = 0
	}
	if(config.Starttime < 0){
		config.Starttime = 0
	}
	if(config.Stopwaitsecs <= 0){
		config.Stopwaitsecs = 1
	}
	if(config.Signal == ""){
		config.Signal = "SIGTERM"
	}
	if(config.Dir == ""){
		config.Dir = "NONE"
	}
	if(config.Stderr == ""){
		config.Stderr = "NONE"
	}
	if(config.Stdout == ""){
		config.Stdout = "NONE"
	}
	if(config.Restart == ""){
		config.Restart = "unexpected"
	}
	if(config.Exit == nil){
		config.Exit = []int{0} 
	}
	if config.Env == nil {
		config.Env = map[string]string{}
	}
	if(config.Exit != nil){
	for i := 0; i < len(config.Exit); i++{
		if(config.Exit[i] < 0 || config.Exit[i] > 255){
			config.Exit[i] = 0;
		}
	}
	if(config.MaxCons == 0 ) {
		config.MaxCons = 200
		fmt.Println(config.MaxCons)
	}
}
}

func checkValidity(config *structs.ConfigPars) {
	parts := strings.Fields(config.Command)
	if len(parts) == 0 || parts[0] == "" {
    fmt.Println("ERROR: command is empty for program")
    return
}
    _, err := exec.LookPath(parts[0])
	if(err != nil) {
		fmt.Println("Error while executing the command ------->", err)
		os.Exit(1)
	}
	if config.Restart != "unexpected" && config.Restart != "always" && config.Restart != "never" {
		fmt.Println("invalid restart value:", config.Restart)
		os.Exit(1)
	}
	if (config.Signal != "SIGTERM" && config.Signal != "SIGKILL" && config.Signal != "SIGINT" && config.Signal != "SIGHUP" && config.Signal != "SIGQUIT"){
		fmt.Println("Check the signal ")
		os.Exit(1)
	}
	if config.Dir != "NONE" {
		_, err_dir := os.Stat(config.Dir)
		if err_dir != nil {
			fmt.Println("ERROR:", err_dir)
			os.Exit(1)
		}
	}
	 if config.Stdout != "NONE" {
		_, err_out := os.Stat(config.Stdout)
		if err_out != nil {
			fmt.Println("ERROR:", err_out)
		}
		chec_extention_validity(config.Stdout)
	}
	if config.Stderr != "NONE" {
		_, std_err := os.Stat(config.Stderr)
		if std_err != nil {
			fmt.Println("ERROR:", std_err)
		}
		chec_extention_validity(config.Stderr)

	}
	check_umask(config.Umask)
}

func check_umask(umask string){
	if(len(umask) != 3 || umask[0] != '0'){
		fmt.Println("Error check umask")
		os.Exit(1)
	}
	_, err:= strconv.ParseInt(umask, 8 ,64)
	if(err != nil){
		fmt.Println("ERROR=======>", err)
		os.Exit(1)
	}
}

func chec_extention_validity(file_name string){
	Extention := filepath.Ext(file_name)
	if (file_name == "stdout" || file_name == "stderr"){
		return
	}else if(Extention != ".txt"){
		fmt.Println("check STDOUT or STDERR file's extention", file_name)
		os.Exit(1)
	}
}