package modeladapter

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

// The embedded descriptor contains Value and its dependencies from OpenSysML
// v0.13.0 (df402e904b2d227aef4718b908adcf3630241706).
//
//go:embed opensysml-value-v0.13.0.binpb
var nativeValueSchemaBytes []byte

var nativeValueSchema = sync.OnceValues(func() (protoreflect.MessageDescriptor, error) {
	schema := new(descriptorpb.FileDescriptorProto)
	if err := proto.Unmarshal(nativeValueSchemaBytes, schema); err != nil {
		return nil, err
	}
	file, err := protodesc.NewFile(schema, nil)
	if err != nil {
		return nil, err
	}
	value := file.Messages().ByName("Value")
	if value == nil || value.Oneofs().Len() != 1 {
		return nil, errors.New("native value schema has no Value kind")
	}
	return value, nil
})

func displayNativeScenarioValue(raw json.RawMessage) (string, error) {
	schema, err := nativeValueSchema()
	if err != nil {
		return "", fmt.Errorf("load native value schema: %w", err)
	}
	message := dynamicpb.NewMessage(schema)
	if err := protojson.Unmarshal(raw, message); err != nil {
		return "", fmt.Errorf("invalid native typed observation: %w", err)
	}
	kind := message.WhichOneof(schema.Oneofs().Get(0))
	if !completeNativeProtoValue(message, schema) {
		return "", errors.New("native observation contains an absent or unsupported typed value")
	}
	if kind.JSONName() == "intValue" {
		var fields map[string]json.RawMessage
		_ = json.Unmarshal(raw, &fields)
		literal := fields[kind.JSONName()]
		if len(literal) == 0 || literal[0] != '"' {
			return "", errors.New("native integer observation requires a ProtoJSON decimal string")
		}
		return strconv.FormatInt(message.Get(kind).Int(), 10), nil
	}
	canonical, err := protojson.Marshal(message)
	if err != nil {
		return "", err
	}
	if kind.JSONName() != "realValue" && kind.JSONName() != "boolValue" && kind.JSONName() != "stringValue" {
		var compact bytes.Buffer
		if err := json.Compact(&compact, canonical); err != nil {
			return "", err
		}
		return compact.String(), nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(canonical, &fields); err != nil {
		return "", err
	}
	return string(fields[kind.JSONName()]), nil
}

// ProtoJSON accepts an empty message for a nested oneof. OpenSysML's
// unsupported-value marker is also a structural value with no native form.
func completeNativeProtoValue(message protoreflect.Message, schema protoreflect.MessageDescriptor) bool {
	if message.Descriptor().FullName() == schema.FullName() {
		kind := message.WhichOneof(schema.Oneofs().Get(0))
		if kind == nil || (kind.JSONName() == "null" && message.Get(kind).String() != "") {
			return false
		}
	}
	complete := true
	message.Range(func(field protoreflect.FieldDescriptor, value protoreflect.Value) bool {
		switch {
		case field.IsMap() && field.MapValue().Message() != nil:
			value.Map().Range(func(_ protoreflect.MapKey, child protoreflect.Value) bool {
				complete = completeNativeProtoValue(child.Message(), schema)
				return complete
			})
		case field.IsList() && field.Message() != nil:
			list := value.List()
			for i := 0; i < list.Len() && complete; i++ {
				complete = completeNativeProtoValue(list.Get(i).Message(), schema)
			}
		case !field.IsMap() && !field.IsList() && field.Message() != nil:
			complete = completeNativeProtoValue(value.Message(), schema)
		}
		return complete
	})
	return complete
}
