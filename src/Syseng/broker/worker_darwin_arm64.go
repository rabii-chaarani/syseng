package broker

import (
	"context"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/workerlaunch"
)

type WorkerScratchGrant = workerlaunch.WorkerScratchGrant
type WorkerLaunch = workerlaunch.WorkerLaunch
type RunningWorker = workerlaunch.RunningWorker

func NewWorkerScratchGrant(scratch, input string) (*WorkerScratchGrant, error) {
	return workerlaunch.NewWorkerScratchGrant(scratch, input)
}

func StartWorker(ctx context.Context, launch WorkerLaunch) (*RunningWorker, error) {
	return workerlaunch.StartWorker(ctx, launch)
}
