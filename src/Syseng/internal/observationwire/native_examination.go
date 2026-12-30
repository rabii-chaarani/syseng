package observationwire

import "os"

const ExamineOperation = "syseng_examine_codebase"
const ValidateOperation = "syseng_validate_drafts"

func IsExamination(op string) bool { return op == ExamineOperation || op == ValidateOperation }
func NativeExaminationEnabled() bool {
	return os.Getenv("SYSENG_ENABLE_NATIVE_UC14") == "1" && os.Getenv("SYSENG_ENABLE_REVIEW_EVIDENCE") == "1"
}
