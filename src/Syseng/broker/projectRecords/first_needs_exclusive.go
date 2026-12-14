package projectRecords

import (
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// The unguarded generic lanes never accept a first-use selector or writer.
// Only the managed path holds the non-serializable, one-use capabilities.
func invalidFirstRead(s *bc.RecordSelection) bool {
	return s == nil || !validCaller(s.Caller) || s.FirstNeedsRead != nil
}

func invalidFirstUpdate(u *bc.ProjectRecordUpdate) bool {
	return u == nil || !validCaller(u.Caller) || u.FirstNeedsCreate != nil || u.DraftStageSchedule != nil
}
