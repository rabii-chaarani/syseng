package observationwire

const DesignInputSchema = `{
	"type":"object","additionalProperties":false,
	"properties":{
		"problemInput":{"type":"object","additionalProperties":false,"properties":{"text":{"type":"string"},"supportingMaterialReferences":{"type":"array","items":{"type":"string"}}}},
		"needsInput":{"type":"object","additionalProperties":false,"properties":{
			"problemContext":{"type":"string"},"affectedStakeholders":{"$ref":"#/$defs/strings"},
			"desiredOutcomes":{"$ref":"#/$defs/strings"},"rationale":{"$ref":"#/$defs/strings"},
			"examples":{"$ref":"#/$defs/strings"},"signsOfSuccess":{"$ref":"#/$defs/strings"},
			"knownConstraints":{"$ref":"#/$defs/strings"},"openQuestions":{"$ref":"#/$defs/strings"}}},
		"simulation":{"type":"object","additionalProperties":false,"properties":{
			"modelKey":{"type":"string"},"scenarioKey":{"type":"string"},"suppliedInputs":{"$ref":"#/$defs/strings"}}},
		"draft":{"type":"object","additionalProperties":false,"required":["stageName","baseRevision","files"],
			"properties":{"stageName":{"type":"string"},"baseRevision":{"type":"string"},"files":{"type":"array","minItems":1,"items":{"type":"object","required":["path","contents"],"additionalProperties":false,"properties":{"path":{"type":"string"},"contents":{"type":"string"}}}}}}
	},
	"$defs":{"strings":{"type":"array","items":{"type":"string"}}}
	}`

const SourceGenerationInputSchema = `{"type":"object","properties":{"model":{"type":"object","properties":{"modelEntry":{"type":"string"},"snapshotKey":{"type":"string"}},"required":["modelEntry","snapshotKey"],"additionalProperties":false},"targetLanguage":{"type":"string"}},"required":["model","targetLanguage"],"additionalProperties":false}`
