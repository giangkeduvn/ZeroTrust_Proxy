package health

import "time"

type Status struct {
	Service string
	Healthy bool
	CheckedAt time.Time
}

func Check(name string) Status {
	return Status{Service: name, Healthy: true, CheckedAt: time.Now().UTC()}
}
