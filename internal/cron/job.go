package cron

import "time"

type CronJob struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Command   string    `json:"command"`
	Schedule  string    `json:"schedule"`
	Stopped   bool      `json:"stopped"`
	Logging   bool      `json:"logging"`
	CreatedAt time.Time `json:"created_at"`
	Saved     bool      `json:"saved"`
}

func NewJob(name, command, schedule string) *CronJob {
	return &CronJob{
		Name:      name,
		Command:   command,
		Schedule:  schedule,
		Stopped:   false,
		Logging:   false,
		CreatedAt: time.Now(),
		Saved:     false,
	}
}
