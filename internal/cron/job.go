package cron

type CronJob struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Command      string       `json:"command"`
	Schedule     string       `json:"schedule"`
	Stopped      bool         `json:"stopped"`
	Zone         ScheduleZone `json:"-"`
	CustomPath   string       `json:"-"`
	PathMismatch bool         `json:"-"`
}

// NativeCommand includes the verified shell prefix. Use it wherever the
// complete command would otherwise be executed or written back to cron.
func (j CronJob) NativeCommand() string {
	if j.CustomPath != "" {
		return exportStart + j.CustomPath + exportEnd + j.Command
	}
	return j.Command
}

func NewJob(name, command, schedule string) *CronJob {
	return &CronJob{
		Name:     name,
		Command:  command,
		Schedule: schedule,
	}
}
