package simpleScenario

import (
	"fmt"
	"flag"
	"os"
)

func GoSimpleScenario(){
	fmt.Println("Go simple scenaio is running.")
}

func SimpleScenarioCaller(){
	deployCmd := flag.NewFlagSet("deploy", flag.ExitOnError)
	envPtr := deployCmd.String("env", "development", "It is string and points to deployment environment (development, production, staging.....)")
	replicasPtr := deployCmd.Int("replicas", 1, "It is the number of servers you want to run on the cloud environment")

	statusCmd := flag.NewFlagSet("status", flag.ExitOnError)
	serverNamePtr := statusCmd.String("name", "", "Server name which you want to check the status")
	dataFormatPtr := statusCmd.String("format", "json", "Data format you intended to get for status such as json, yaml")


    switch os.Args[1]{
	case "deploy":
		deployCmd.Parse(os.Args[2:])
		targetApp := deployCmd.Args()
		if len(targetApp) == 1{
		 fmt.Println("You have deployed", *replicasPtr, "replicas on", *envPtr, "environment for", targetApp[0])
		} else if len(targetApp) == 0{
			fmt.Println("You have to specific your target application")
			os.Exit(1)
		} else{
           fmt.Println("Specifiy just one app at a time")
		   os.Exit(1)
		}
	case "status":
		statusCmd.Parse(os.Args[2:])
		if *dataFormatPtr == "yaml"{
			fmt.Println("You got data in yaml format for server", *serverNamePtr)
		}else{
			fmt.Println("You got data in json format for server", *serverNamePtr)
		}
	default:
		fmt.Println("Enter the correct flag")
		os.Exit(1)
	}
}