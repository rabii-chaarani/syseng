package modeladapter

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
)

type apiElement struct {
	Visibility          string          `json:"visibility"`
	ImportedMembership  apiReference    `json:"importedMembership"`
	ImportedNamespace   apiReference    `json:"importedNamespace"`
	Subject             apiReference    `json:"subject"`
	IsNegated           bool            `json:"isNegated"`
	Type                string          `json:"@type"`
	ID                  string          `json:"@id"`
	Owner               apiReference    `json:"owner"`
	SourceDocument      string          `json:"sysx:sourceDocument"`
	QualifiedName       string          `json:"qualifiedName"`
	Name                string          `json:"name"`
	Direction           string          `json:"direction"`
	Input               []apiReference  `json:"input"`
	Output              []apiReference  `json:"output"`
	Argument            []apiReference  `json:"argument"`
	ArgumentName        string          `json:"sysx:argumentName"`
	Function            apiReference    `json:"function"`
	Referent            apiReference    `json:"referent"`
	Operator            string          `json:"operator"`
	OwnedRelationship   []apiReference  `json:"ownedRelationship"`
	OwnedAttribute      []apiReference  `json:"ownedAttribute"`
	Client              []apiReference  `json:"client"`
	Supplier            []apiReference  `json:"supplier"`
	Specific            apiReference    `json:"specific"`
	General             apiReference    `json:"general"`
	MemberElement       apiReference    `json:"memberElement"`
	OwnedMemberElement  apiReference    `json:"ownedMemberElement"`
	MemberElementID     string          `json:"memberElementId"`
	NestedConnection    []apiReference  `json:"nestedConnection"`
	EffectiveUsage      []apiReference  `json:"usage"`
	SourceFeature       apiReference    `json:"sourceFeature"`
	TargetFeature       json.RawMessage `json:"targetFeature"`
	ActionDefinition    []apiReference  `json:"actionDefinition"`
	Redefines           apiReference    `json:"redefines"`
	TypedBy             json.RawMessage `json:"type"`
	LowerBound          apiReference    `json:"lowerBound"`
	UpperBound          apiReference    `json:"upperBound"`
	IsDefault           bool            `json:"isDefault"`
	IsOrdered           bool            `json:"isOrdered"`
	IsComposite         *bool           `json:"isComposite"`
	IsUnique            *bool           `json:"isUnique"`
	IsLibraryElement    bool            `json:"isLibraryElement"`
	Body                *string         `json:"body"`
	IsAbstract          *bool           `json:"isAbstract"`
	CompletedProperties []string        `json:"sysx:completedProperties"`
	DocumentedElement   apiReference    `json:"documentedElement"`
	MetadataDefinition  apiReference    `json:"metadataDefinition"`
	AnnotatedElement    json.RawMessage `json:"annotatedElement"`
	Value               json.RawMessage `json:"value"`
	NoteText            *string         `json:"sysx:noteText"`
}

type apiReference struct {
	ID string `json:"@id"`
}

func readAPIElements(path string) ([]apiElement, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read OpenSysML API export: %w", err)
	}
	defer file.Close()
	return decodeAPIElements(json.NewDecoder(file))
}

func decodeAPIElements(decoder *json.Decoder) ([]apiElement, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, fmt.Errorf("decode OpenSysML API export: %w", err)
	}
	if token != json.Delim('[') {
		return nil, errors.New("decode OpenSysML API export: expected an array")
	}
	var elements []apiElement
	for decoder.More() {
		var element apiElement
		if err := decoder.Decode(&element); err != nil {
			return nil, fmt.Errorf("decode OpenSysML API export: %w", err)
		}
		elements = append(elements, element)
	}
	if token, err := decoder.Token(); err != nil {
		return nil, fmt.Errorf("decode OpenSysML API export: %w", err)
	} else if token != json.Delim(']') {
		return nil, errors.New("decode OpenSysML API export: expected array end")
	}
	return elements, nil
}

func hasCompletedProperty(element apiElement, property string) bool {
	return slices.Contains(element.CompletedProperties, property)
}
