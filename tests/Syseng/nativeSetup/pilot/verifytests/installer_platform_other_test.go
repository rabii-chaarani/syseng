//go:build !unix

package pilot_test

import "testing"

func TestInstallerSourceControlsRequireUnix(t *testing.T) {
	t.Skip("installer source controls require Unix /bin/sh; bounded transfer also requires /usr/bin/perl and /private/tmp")
}
