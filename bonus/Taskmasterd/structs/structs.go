package structs

import "os"

type Taskmaster struct {
	ChildProcess []*Subprocess
}



type Config struct {
    Programs map[string]ConfigPars `yaml:"programs"`
}

type ConfigPars struct {
	Command		 string `yaml:"command"`
	Numprocs	 int `yaml:"numprocs"`
	Autostart	 bool `yaml:"autostart"`
    Restart		 string `yaml:"restart"`
    Exit		 []int `yaml:"exitcodes"`
    Env			 map[string]string `yaml:"env"`
    Stdout string `yaml:"stdout"`
	Stderr string `yaml:"stderr"`
    Dir		string `yaml:"workdir"`
    Startretries int `yaml:"startretries"`
    Starttime  int	`yaml:"starttime"`
	Umask string `yaml:"umask"`
	Signal string  `yaml:"stopsignal"`
	Stopwaitsecs int `yaml:"stopwaitsecs"`
	MaxCons int `yaml:"maxMemoryConsumption"`

}


type ProcessState struct {
	Process_name string
	Pid int
	FdMaster *os.File
	Status string
	Retrytimes int
	StartTime int  //change it later for Time.time after reading about it
}

type Subprocess struct {
	Conf *ConfigPars // config data
	Stat *ProcessState  // runtime data
	Stopchan chan bool
	PtyEnable bool 
}
