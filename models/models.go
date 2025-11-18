package models

import "time"

type Task struct{
	Id int16
	Description string
	Status string
	CreatedAt time.Time
	UpdatedAt time.Time
}
