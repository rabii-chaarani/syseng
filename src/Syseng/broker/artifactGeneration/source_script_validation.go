package artifactgeneration

import "fmt"

func sourceScriptPrevalidate(plan *sourcePortablePlan, language string) error {
	for _, unit := range plan.units {
		if err := sourceScriptPrevalidateUnit(unit, language); err != nil {
			return err
		}
	}
	sourceScriptMarkShadowedCalls(plan)
	return nil
}

func sourceScriptPrevalidateUnit(unit *sourcePortableUnit, language string) error {
	if unit.blocked {
		return nil
	}
	functions := make([]sourceScriptFunction, 0, len(unit.declarations))
	for _, declaration := range unit.declarations {
		function, err := sourceScriptSignature(declaration)
		if err != nil {
			sourcePortableBlockUnit(unit, err.Error())
			return nil
		}
		function.Statement = "throw new Error(\"unimplemented\");"
		functions = append(functions, function)
	}
	source, err := sourceScriptRenderTemplate(sourceScriptFileTemplate, sourceScriptTemplateInput{Declarations: functions})
	if err != nil {
		return err
	}
	if _, diagnostic := sourceScriptTransform(source, unit.outputPath(".ts")); diagnostic != "" {
		sourcePortableBlockUnit(unit, fmt.Sprintf("unsupported %s signature: %s", language, diagnostic))
	}
	return nil
}
