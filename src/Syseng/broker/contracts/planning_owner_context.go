package contracts

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const planningOwnerContextVersion = "syseng-planning-save-context-v1"
const planningOwnerContextType = "SysengUC02TrustedSaveRecovery::RecordedPlanningSaveContext"

// DecodePlanningOwnerContext restores the typed model values from the exact
// durable checkpoint envelope without substituting caller or revision evidence.
func DecodePlanningOwnerContext(encoded string) (modelvalue.Record, error) {
	raw, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || base64.StdEncoding.EncodeToString(raw) != encoded || !utf8.Valid(raw) || !json.Valid(raw) {
		return modelvalue.Record{}, errors.New("invalid encoded Planning owner context")
	}
	var envelope struct {
		Version string            `json:"version"`
		Context modelvalue.Record `json:"context"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&envelope); err != nil {
		return modelvalue.Record{}, err
	}
	if envelope.Version != planningOwnerContextVersion || envelope.Context.Type != planningOwnerContextType ||
		envelope.Context.Fields == nil {
		return modelvalue.Record{}, errors.New("unrecognized Planning owner context")
	}
	for name, field := range envelope.Context.Fields {
		value, err := planningContextValue(field)
		if err != nil {
			return modelvalue.Record{}, err
		}
		envelope.Context.Fields[name] = value
	}
	canonical, err := json.Marshal(envelope)
	if err != nil || !bytes.Equal(raw, canonical) {
		return modelvalue.Record{}, errors.New("noncanonical Planning owner context")
	}
	return envelope.Context, nil
}

func planningContextValue(raw any) (modelvalue.Value, error) {
	switch value := raw.(type) {
	case nil, bool, string:
		return value, nil
	case json.Number:
		return strconv.ParseInt(string(value), 10, 64)
	case []any:
		values := make(modelvalue.Sequence, len(value))
		for index, element := range value {
			converted, err := planningContextValue(element)
			if err != nil {
				return nil, err
			}
			values[index] = converted
		}
		return values, nil
	case map[string]any:
		kind, validType := value["Type"].(string)
		fields, validFields := value["Fields"].(map[string]any)
		if len(value) != 2 || !validType || kind == "" || !validFields {
			return nil, errors.New("invalid typed record in Planning owner context")
		}
		record := modelvalue.Record{Type: kind, Fields: make(modelvalue.Slots, len(fields))}
		for name, field := range fields {
			converted, err := planningContextValue(field)
			if err != nil {
				return nil, err
			}
			record.Fields[name] = converted
		}
		return record, nil
	default:
		return nil, errors.New("invalid value in Planning owner context")
	}
}
