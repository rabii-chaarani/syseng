package observationwire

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
