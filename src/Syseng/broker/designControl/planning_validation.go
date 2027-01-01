package designcontrol

import api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"

func (f *StandaloneFinal) ValidatedDesign() (ValidatedDesign, error) {
	var none ValidatedDesign
	q, c := f.Qualification, f.Current
	if c.Phase != "complete" || !identified(c.Key, c.Attempt) || c.Reviewer != f.Reviewer || f.Reviewer.Role != api.CallerRoleEngineer ||
		c.Assembly != q.Fingerprint || c.Qualification != designDigest(q) || !completedStandalone(c, q.Design, q.Revision) {
		return none, errStandalone
	}
	if _, _, _, err := f.assembly(); err != nil {
		return none, err
	}
	return f.planningScope()
}
