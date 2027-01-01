package broker

import "bytes"

// WithQualification binds delivery to the launcher's enrolled workspace.
// No agent or browser request supplies a checkpoint, scenarios or reviewer.
func (d WorkspaceDelivery) WithQualification(data []byte) (WorkspaceDelivery, error) {
	reader := d.Reviews.Design
	if reader == nil || reader.Records == nil || d.Reviews.Enrolled == nil || len(data) == 0 || !bytes.Equal(data, reader.Qualification) {
		return WorkspaceDelivery{}, errDelivery
	}
	bound := *reader
	bound.Enrolled = d.Reviews.Enrolled
	bound.Qualification = bytes.Clone(data)
	d.reader = &bound
	return d, nil
}
