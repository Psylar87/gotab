package cron

type CronJob struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Command  string       `json:"command"`
	Schedule string       `json:"schedule"`
	Stopped  bool         `json:"stopped"`
	Zone     ScheduleZone `json:"-"`
}

func NewJob(name, command, schedule string) *CronJob {
	return &CronJob{
		Name:     name,
		Command:  command,
		Schedule: schedule,
	}
}
