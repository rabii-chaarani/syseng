package designcontrol

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
)

type OpeningDesignTrace struct {
	Question      string
	Captured      *contracts.UC01CapturedNeeds `json:"-"`
	InitialState  string
	FinalState    string
	CaptureAction string
	OrderAction   string
}

func observeOpeningDesign(initial string, result modelruntime.Snapshot) OpeningDesignTrace {
	trace := OpeningDesignTrace{InitialState: initial, FinalState: result.State}
	for _, step := range result.Trace {
		if step.Kind != "action" {
			continue
		}
		switch step.Name {
		case "SysengUC01Capture::CaptureNeeds::captureRequiredInformation":
			trace.CaptureAction = "captureRequiredInformation"
		case "SysengUC01Capture::SelectStageOrder::selectOrder":
			trace.OrderAction = "selectOrder"
		}
	}
	return trace
}
