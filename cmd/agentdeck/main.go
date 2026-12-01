package main

import (
	"fmt"
	"log"

	"github.com/Maan-Sharma/agentdeck/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	printAppInfo(cfg)
}

func printAppInfo(cfg config.Config) {
	fmt.Println("Application:", "AgentDeck")
	fmt.Println("Version:", "0.1.0")
	fmt.Println("Port:", cfg.Port)
	fmt.Println("Host:", cfg.Host)
	fmt.Println("Home:", cfg.Home)
	fmt.Println("Tmux Socket:", cfg.TmuxSocket)
}
