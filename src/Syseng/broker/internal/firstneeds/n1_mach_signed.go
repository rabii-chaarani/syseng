package firstneeds

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
)

type signedFrame struct {
	Body      []byte `json:"body"`
	Signature []byte `json:"signature"`
}

func signedJSON(value any) []byte {
	data, _ := json.Marshal(value)
	return data
}

func decodeSignedJSON(data []byte, value any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var extra any
	if !errors.Is(decoder.Decode(&extra), io.EOF) {
		return ErrUnverified
	}
	return nil
}

func signFrame(key ed25519.PrivateKey, body []byte) signedFrame {
	return signedFrame{Body: bytes.Clone(body), Signature: ed25519.Sign(key, body)}
}

func marshalSignedFrame(value any, key ed25519.PrivateKey) ([]byte, error) {
	body, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return marshalSignedBytes(body, key)
}

func marshalSignedBytes(body []byte, key ed25519.PrivateKey) ([]byte, error) {
	if len(key) != ed25519.PrivateKeySize {
		return nil, ErrUnverified
	}
	return json.Marshal(signFrame(key, body))
}

func verifyFrame(data []byte, key ed25519.PublicKey, want []byte) error {
	frame, err := readSignedFrame(data, key)
	if err != nil || !bytes.Equal(frame.Body, want) {
		return ErrUnverified
	}
	return nil
}

func readSignedFrame(data []byte, key ed25519.PublicKey) (signedFrame, error) {
	var frame signedFrame
	if len(key) != ed25519.PublicKeySize || decodeSignedJSON(data, &frame) != nil ||
		!bytes.Equal(data, signedJSON(frame)) || len(frame.Signature) != ed25519.SignatureSize ||
		!ed25519.Verify(key, frame.Body, frame.Signature) {
		return signedFrame{}, ErrUnverified
	}
	return frame, nil
}

func readSignedJSON[T any](data []byte, key ed25519.PublicKey) (T, error) {
	var value T
	frame, err := readSignedFrame(data, key)
	if err != nil || decodeSignedJSON(frame.Body, &value) != nil || !bytes.Equal(frame.Body, signedJSON(value)) {
		return value, ErrUnverified
	}
	return value, nil
}
