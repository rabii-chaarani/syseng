package contracts

import "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"

type StartExamination struct {
	Repository SnapshotSelection       `json:"repository"`
	Scope      string                  `json:"scope"`
	Intent     modelvalue.List[string] `json:"intent"`
}

func (StartExamination) ModelType() string { return "SysengWorkspaceInterface::StartExamination" }
func (StartExamination) IsEngineerCall()   {}
func (StartExamination) IsWorkflowCall()   {}

type ExaminationIntake struct {
	Id            string                  `json:"id"`
	Scope         string                  `json:"scope"`
	Intent        modelvalue.List[string] `json:"intent"`
	ExaminationId *string                 `json:"examinationId,omitempty"`
}

func (ExaminationIntake) ModelType() string { return "SysengWorkspaceInterface::ExaminationIntake" }

type ReadExamination struct {
	IntakeId string `json:"intakeId"`
}

func (ReadExamination) ModelType() string { return "SysengWorkspaceInterface::ReadExamination" }
func (ReadExamination) IsEngineerCall()   {}
func (ReadExamination) IsWorkflowCall()   {}
