package optimize

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/theBucky/eggy/internal/command"
	"golang.org/x/sys/unix"
)

type Usage struct {
	Used  int64 `json:"used"`
	Total int64 `json:"total"`
}

type Machine struct {
	Memory   Usage     `json:"memory"`
	Disk     Usage     `json:"disk"`
	BootedAt time.Time `json:"bootedAt"`
}

func memoryUsed(ctx context.Context) (int64, error) {
	stats, err := command.Command{Path: "/usr/bin/vm_stat", Timeout: 5 * time.Second}.Output(ctx)
	if err != nil {
		return 0, err
	}

	var unread error

	read := func(pattern, label string) int64 {
		match := regexp.MustCompile(pattern).FindStringSubmatch(stats)
		if match == nil {
			unread = fmt.Errorf("vm_stat no longer reports %s.", label)
			return 0
		}

		value, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil {
			unread = err
		}

		return value
	}

	pages := func(label string) int64 {
		return read(`(?m)^`+label+`:\s+(\d+)\.$`, strconv.Quote(label))
	}

	app := pages("Anonymous pages") - pages("Pages purgeable")
	used := app + pages("Pages wired down") + pages("Pages occupied by compressor")

	return used * read(`page size of (\d+) bytes`, "its page size"), unread
}

func (s *Service) Inspect(ctx context.Context) (Machine, error) {
	used, err := memoryUsed(ctx)
	if err != nil {
		return Machine{}, err
	}

	memory, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		return Machine{}, err
	}

	booted, err := unix.SysctlTimeval("kern.boottime")
	if err != nil {
		return Machine{}, err
	}

	var disk unix.Statfs_t
	if err := unix.Statfs("/", &disk); err != nil {
		return Machine{}, err
	}

	return Machine{
		Memory: Usage{Used: used, Total: int64(memory)},
		// Every APFS volume in the container shares its free space.
		Disk: Usage{
			Used:  int64(disk.Blocks-disk.Bavail) * int64(disk.Bsize),
			Total: int64(disk.Blocks) * int64(disk.Bsize),
		},
		BootedAt: time.Unix(booted.Unix()),
	}, nil
}
