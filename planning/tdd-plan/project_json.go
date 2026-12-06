// Keep the compatibility projection stream as plain JSON. The caller
// can read the projected task map without parsing progress messages.
package main

import (
	"fmt"
	"io"
)

// executeProject writes only projected tasks so legacy callers receive plain JSON.
func executeProject(input io.Reader, output io.Writer) error {
	data, err := io.ReadAll(input)
	if err != nil {
		return err
	}
	result, err := projectRequest(data)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(output, string(result))
	return err
}
