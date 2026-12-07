package domain

import "github.com/google/uuid"

type Driver struct {
	id           uuid.UUID
	name         string
	isPrivileged bool
}

func NewDriver(name string, isPrivileged bool) *Driver {
	return &Driver{
		id:           uuid.New(),
		name:         name,
		isPrivileged: isPrivileged,
	}
}

func (d *Driver) ID() uuid.UUID      { return d.id }
func (d *Driver) Name() string       { return d.name }
func (d *Driver) IsPrivileged() bool { return d.isPrivileged }

func (d *Driver) SetName(name string) {
	d.name = name
}

func (d *Driver) SetIsPrivileged(isPrivileged bool) {
	d.isPrivileged = isPrivileged
}
