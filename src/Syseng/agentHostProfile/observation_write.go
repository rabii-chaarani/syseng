package agentHostProfile

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"net"
)

func writeObservationRequest(conn net.Conn, request observationEnvelope) error {
	frame, err := json.Marshal(request)
	if err != nil {
		return err
	}
	frame = append(frame, '\n')
	_, err = io.Copy(conn, bytes.NewReader(frame))
	return err
}
