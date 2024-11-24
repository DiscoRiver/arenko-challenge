// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package core

type Core struct {
	essentials *Essentials
}

func New(essentials *Essentials) *Core {
	return &Core{essentials: essentials}
}

// Essentials getter.
func (c Core) Essentials() *Essentials {
	return c.essentials
}
