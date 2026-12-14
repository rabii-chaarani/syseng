package gates

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func decodeReceipt(contents string) (*receipt, error) {
	if strings.TrimSpace(contents) == "" {
		return nil, fmt.Errorf("receipt is empty")
	}
	if err := rejectDuplicateJSONKeys(contents); err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(strings.NewReader(contents))
	decoder.DisallowUnknownFields()
	var value receipt
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("invalid JSON receipt: %w", err)
	}
	var trailing any
	if err := validateJSONEnd(decoder.Decode(&trailing)); err != nil {
		return nil, err
	}
	return &value, nil
}

func validateJSONEnd(err error) error {
	switch err {
	case io.EOF:
		return nil
	case nil:
		return fmt.Errorf("receipt contains multiple JSON values")
	default:
		return fmt.Errorf("invalid trailing receipt data: %w", err)
	}
}
