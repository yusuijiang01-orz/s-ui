package cronjob

import "github.com/alireza0/s-ui/service"

type TrafficGuardJob struct{}

func NewTrafficGuardJob() *TrafficGuardJob { return &TrafficGuardJob{} }

func (j *TrafficGuardJob) Run() { service.RunTrafficGuard() }
