package model

import "time"

type Executor struct {
	ID        string
	Name      Name
	CreatedAt time.Time
}

type ExecutorWithKey struct {
	Executor
	APIKey string
}
