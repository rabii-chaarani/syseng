package agentHostProfile

import "errors"

func canceledRequestID(root map[string]any) (nativeIDKey, error) {
	params, ok := root["params"].(map[string]any)
	if !ok {
		return nativeIDKey{}, errors.New("cancellation parameters must be an object")
	}
	if meta, exists := params["_meta"]; exists {
		if _, ok := meta.(map[string]any); !ok {
			return nativeIDKey{}, errors.New("cancellation metadata must be an object")
		}
	}
	value, exists := params["requestId"]
	if !exists {
		return nativeIDKey{}, errors.New("cancellation request ID is required")
	}
	id, _, err := nativeID(value)
	if err != nil {
		return nativeIDKey{}, err
	}
	if reason, exists := params["reason"]; exists {
		if _, ok := reason.(string); !ok {
			return nativeIDKey{}, errors.New("cancellation reason must be a string")
		}
	}
	return id, nil
}
