package terminal

import (
	"fmt"
	"time"

	"db-monitor/internal/checks"
	"db-monitor/internal/config"
)

func Run(cfg config.Config) {
	interval := time.Duration(cfg.RefreshInterval) * time.Second
	for {
		results := checks.Run(cfg)
		fmt.Print("\033[H\033[2J")
		fmt.Printf("DB Cluster Monitor · %s\n\n", time.Now().Format("15:04:05"))
		for _, r := range results {
			fmt.Printf("%-24s %-12s\n", r.Name, r.Status)
			for _, line := range r.Details {
				fmt.Printf("  %s\n", line)
			}
			if r.Error != nil {
				fmt.Printf("  %s\n", *r.Error)
			}
			fmt.Println()
		}
		fmt.Printf("Next refresh in %ds · Ctrl+C to exit\n", cfg.RefreshInterval)
		time.Sleep(interval)
	}
}
