package observationwire

import (
	"encoding/json"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"os"
	"sync"
)

const DesignInputSchema = `{
	"type":"object","additionalProperties":false,"required":["problemInput"],
	"properties":{
		"problemInput":{"type":"object","additionalProperties":false,"required":["text"],"properties":{"text":{"type":"string","pattern":"\\S"},"supportingMaterialReferences":{"type":"array","items":{"type":"string"}}}},
		"needsInput":{"type":"object","additionalProperties":false,"properties":{
			"problemContext":{"type":"string"},"affectedStakeholders":{"$ref":"#/$defs/strings"},
			"desiredOutcomes":{"$ref":"#/$defs/strings"},"rationale":{"$ref":"#/$defs/strings"},
			"examples":{"$ref":"#/$defs/strings"},"signsOfSuccess":{"$ref":"#/$defs/strings"},
			"knownConstraints":{"$ref":"#/$defs/strings"},"openQuestions":{"$ref":"#/$defs/strings"}}}
	},
	"$defs":{"strings":{"type":"array","items":{"type":"string"}}}
	}`

const SourceGenerationInputSchema = `{"type":"object","properties":{"model":{"type":"object","properties":{"modelEntry":{"type":"string"},"snapshotKey":{"type":"string"}},"required":["modelEntry","snapshotKey"],"additionalProperties":false},"targetLanguage":{"type":"string"}},"required":["model","targetLanguage"],"additionalProperties":false}`

func NativeDesignSchema() string {
	if StandaloneDesignEnabled() {
		return standaloneSchema()
	}
	if NativeDraftEnabled() {
		return draftTool().Schema
	}
	return DesignInputSchema
}

var standaloneSchema = sync.OnceValue(func() string {
	var schema map[string]any
	if err := json.Unmarshal([]byte(draftTool().Schema), &schema); err != nil {
		panic(err)
	}
	delete(schema, "anyOf")
	schema["required"] = []string{"problemInput"}
	schema["dependentRequired"] = map[string][]string{"draft": {"needsInput"}}
	schema["description"] = "Send the problem and answers for guided questions. Repeat the exact complete interview without a draft to resume. To submit, add draft with stageName from nextStage, baseRevision from revision (new when empty), and ordered .sysml files. Wait for independent human review. Never supply approval."
	b, err := json.Marshal(schema)
	if err != nil {
		panic(err)
	}
	return string(b)
})

var draftTool = sync.OnceValue(func() CatalogTool {
	var schema map[string]any
	if err := json.Unmarshal([]byte(DesignInputSchema), &schema); err != nil {
		panic(err)
	}
	key := toolSchema{"type": "string", "pattern": `\S`}
	file := toolObject(toolSchema{"path": key, "contents": toolSchema{"type": "string"}}, "path", "contents")
	schema["properties"].(map[string]any)["draft"] = toolObject(toolSchema{"stageName": key, "baseRevision": key, "files": toolSchema{"type": "array", "items": file, "minItems": 1}}, "stageName", "baseRevision", "files")
	delete(schema, "required")
	schema["anyOf"] = []toolSchema{{"required": []string{"problemInput"}}, {"required": []string{"draft"}}}
	return catalogTool[contracts.DesignCall, contracts.DesignReply](schema)
})

func StandaloneDesignEnabled() bool {
	return os.Getenv("SYSENG_ENABLE_NATIVE_DESIGN") == "1" && os.Getenv("SYSENG_ENABLE_STANDALONE_DESIGN") == "1" && os.Getenv("SYSENG_ENABLE_GOVERNED_DRAFT") != "1"
}

func NativeDraftEnabled() bool {
	return os.Getenv("SYSENG_ENABLE_NATIVE_DESIGN") == "1" && os.Getenv("SYSENG_ENABLE_GOVERNED_DRAFT") == "1"
}
