package main

func (p *graphPlan) missingConsumer(t taskSummary) {
	const integrated = "Syseng.integrated-evidence"
	if _, ok := p.tasks[integrated]; !ok || supportGroup(t.WorkItem) || t.ID == integrated {
		return
	}
	p.resolve(integrated, "missing consumer "+t.ID, "Identify the applicable consumer or supporting scope for "+t.ID+".")
}
