package domain

import (
	"errors"

	"github.com/google/uuid"
)

type Driver struct {
	id           uuid.UUID
	name         string
	isPrivileged bool
}

func NewDriver(name string, isPrivileged bool) (*Driver, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}

	driver := &Driver{
		id:           uuid.New(),
		name:         name,
		isPrivileged: isPrivileged,
	}

	return driver, nil
}

func (d *Driver) ID() uuid.UUID      { return d.id }
func (d *Driver) Name() string       { return d.name }
func (d *Driver) IsPrivileged() bool { return d.isPrivileged }

func (d *Driver) SetName(name string) error {
	if name == "" {
		return errors.New("name is required")
	}

	d.name = name
	return nil
}

func (d *Driver) SetIsPrivileged(isPrivileged bool) error {
	if isPrivileged == d.isPrivileged {
		return errors.New("incoming value is equal to privileged value")
	}

	d.isPrivileged = isPrivileged
	return nil
}
