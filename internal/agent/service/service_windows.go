//go:build windows

package service

import (
	"context"
	"log"

	"golang.org/x/sys/windows/svc"
	agentapp "workstation-cfn/internal/agent/app"
)

const windowsServiceName = "WorkstationCFNAgent"

type workstationService struct {
	client *agentapp.Client
	logger *log.Logger
}

func RunIfNeeded(client *agentapp.Client, logger *log.Logger) (bool, error) {
	isService, err := svc.IsWindowsService()
	if err != nil {
		return false, err
	}
	if !isService {
		return false, nil
	}
	return true, svc.Run(windowsServiceName, &workstationService{client: client, logger: logger})
}

func (service *workstationService) Execute(args []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	const accepts = svc.AcceptStop | svc.AcceptShutdown
	runningStatus := svc.Status{State: svc.Running, Accepts: accepts}
	status <- svc.Status{State: svc.StartPending}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- service.client.Run(ctx, false, service.logger)
	}()

	status <- runningStatus
	for {
		select {
		case request := <-requests:
			switch request.Cmd {
			case svc.Interrogate:
				status <- runningStatus
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending}
				cancel()
				if err := <-done; err != nil {
					service.logger.Print(err)
					return false, 1
				}
				return false, 0
			default:
				service.logger.Printf("unsupported service control command: %v", request.Cmd)
			}
		case err := <-done:
			if err != nil {
				service.logger.Print(err)
				return false, 1
			}
			return false, 0
		}
	}
}
