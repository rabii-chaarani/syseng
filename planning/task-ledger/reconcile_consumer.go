package main

import (
	"strings"
)

func (p *graphPlan) assignConsumer(t taskSummary) {
	id := t.ID
	consumer := t.WorkItem + ".check"
	switch {
	case id == "WindowsX64.runner.readiness":
		consumer = "WindowsX64.verify"
	case id == "GoCompiler.uc02SaveReceiptProjection":
		consumer = "LocalBroker.correlatePlanningSaveReceipt"
	case id == "Syseng.UC05.nativeGo":
		consumer = "MacOSAppleSilicon.verify"
	case strings.HasPrefix(id, "LocalBroker."):
		consumer = "LocalBroker.verify-wiring"
	}
	if _, ok := p.tasks[consumer]; ok && consumer != id {
		p.depend(consumer, id, "component acceptance")
		return
	}
	p.missingConsumer(t)
}
