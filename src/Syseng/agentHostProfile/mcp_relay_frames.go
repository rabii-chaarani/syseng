package agentHostProfile

import (
	"bufio"
	"errors"
	"fmt"
	"io"
)

var errIncompleteMCPFrame = errors.New("incomplete newline-delimited MCP frame")

func readMCPFrame(reader *bufio.Reader) ([]byte, error) {
	frame, err := reader.ReadBytes('\n')
	if err != nil {
		if len(frame) == 0 {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %v", errIncompleteMCPFrame, err)
	}
	return frame, nil
}

func writeFrame(writer io.Writer, frame []byte) error {
	n, err := writer.Write(frame)
	if err != nil {
		return err
	}
	if n != len(frame) {
		return io.ErrShortWrite
	}
	return nil
}
