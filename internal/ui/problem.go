package ui

import (
	"fmt"
	"strings"
)

// problem is a trouble with Docker itself, said so that the learner can act.
type problem struct {
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Next  string `json:"next"`
}

// classify recognises what Docker says when the computer, not the lab, is at
// fault. memory is what the lab needs, in MB.
func classify(said string, memory int, failed bool) *problem {
	if !failed {
		return nil
	}
	lower := strings.ToLower(said)
	has := func(parts ...string) bool {
		for _, part := range parts {
			if strings.Contains(lower, part) {
				return true
			}
		}
		return false
	}
	switch {
	case has("docker is not installed"):
		return &problem{"docker-missing", "Docker is not installed", "Install it from https://docs.docker.com/get-docker/, then try again."}
	case has("docker compose v2 is missing"):
		return &problem{"compose-missing", "Docker Compose v2 is missing", "Install the Docker Compose plugin, then try again."}
	case has("docker is not running", "cannot connect to the docker daemon", "could not reach docker"):
		return &problem{"docker-stopped", "Docker is not running, or you may not use it", "Start Docker. On Linux, check that your user may use it, then try again."}
	case has("no space left on device"):
		return &problem{"disk", "Docker has run out of disk space", "See what uses it with `docker system df`, remove what you no longer need, then try again."}
	case has("cannot allocate memory", "out of memory", "oomkilled", "exit status 137", "exit code: 137"):
		return &problem{"memory", "Docker has run out of memory",
			fmt.Sprintf("This lab needs %d MB. Stop other containers, or give Docker more memory, then try again.", memory)}
	}
	return nil
}
