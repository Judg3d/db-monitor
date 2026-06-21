package checks

import "db-monitor/internal/config"

func Run(cfg config.Config) []Result {
	results := []Result{}
	if cfg.Patroni != nil {
		results = append(results, Patroni(*cfg.Patroni))
	}
	if cfg.MongoDB != nil {
		results = append(results, MongoDB(*cfg.MongoDB))
	}
	if cfg.Garage != nil {
		results = append(results, Garage(*cfg.Garage))
	}
	for _, cert := range cfg.Certificates {
		results = append(results, Certificate(cert))
	}
	for _, backup := range cfg.Backups {
		results = append(results, Backup(backup))
	}
	return results
}
