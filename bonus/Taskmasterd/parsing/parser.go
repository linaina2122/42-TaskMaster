
package parsing
import (	
"fmt"
 "os"
 "gopkg.in/yaml.v3"
 "42-task-master/bonus/Taskmasterd/structs"
)
//a folder in go means a package
//to export a function out the package it should be uppercase
// a lowercase function means in a private package function, means it can't be used out the package
func Parsing(fileName string) structs.Config{
	var config structs.Config
	yaml_file, err := os.ReadFile(fileName)
	if(err != nil){ 
		fmt.Println("error while reading the file =========== > \n", err)
		os.Exit(1)
	}
	err = yaml.Unmarshal(yaml_file, &config)
	if(err != nil) {
		fmt.Println("error while decoding the yaml file ======== > \n", err)
		os.Exit(1)
	}
	for name, program := range config.Programs {
		ParsingChecker(&program)
		config.Programs[name] = program
	}
	return(config)
}


func ParsingChecker(config *structs.ConfigPars){
	setdefault(config)
	checkValidity(config)
}

