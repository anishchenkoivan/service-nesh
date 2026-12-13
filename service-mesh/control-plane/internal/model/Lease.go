package model

import (
	"time"
	"uuid"
)

type Lease struct {
	Id            uuid.UUID
	Service       string
	ServicePath   string
	ServicePort   string
	ManageAddress string
	IssuedAt      time.Time
}
