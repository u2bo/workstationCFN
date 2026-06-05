//go:build !windows

package service

import (
	"log"

	agentapp "workstation-cfn/internal/agent/app"
)

func RunIfNeeded(client *agentapp.Client, logger *log.Logger) (bool, error) {
	return false, nil
}
