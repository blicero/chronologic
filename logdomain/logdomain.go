// /home/krylon/go/src/github.com/blicero/chronologic/logdomain/logdomain.go
// -*- mode: go; coding: utf-8; -*-
// Created on 21. 12. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-12-21 14:00:21 krylon>

// Package logdomain provides symbolic constants for logging.
package logdomain

//go:generate stringer -type=ID

// ID represents a part of the application that wants to write to the log.
type ID uint8

const (
	Engine ID = iota
	Config
)
