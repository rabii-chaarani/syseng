package acceptance

import (
	"slices"
	"strings"
)

func (b *Brief) fromExchange(model []string) {
	b.Gap = "no approved behaviour and observable acceptance criteria for " + b.Scope
	for _, name := range model {
		parts := strings.Split(name, "::")
		if len(parts) != 3 {
			continue
		}
		owner, feature := parts[1], parts[2]
		if b.Scope == owner+".port."+feature+".implement" && slices.Contains(model, parts[0]+"::"+owner) {
			b.bind(name, name, name)
			return
		}
		ends := approved.Connections[name]
		if b.Scope == owner+".wire."+feature && len(ends) == 2 && len(model) == 3 && slices.Contains(model, ends[0]) && slices.Contains(model, ends[1]) {
			b.bind(name, ends[0], ends[1])
			return
		}
	}
}

func (b *Brief) bind(source, left, right string) {
	p, q := approved.Ports[left], approved.Ports[right]
	if p.Contract == "" || p.Contract != q.Contract || len(p.Inputs) == 0 || len(p.Outputs) == 0 {
		return
	}
	if left != right && !((slices.Equal(p.Inputs, q.Inputs) && slices.Equal(p.Outputs, q.Outputs)) || (slices.Equal(p.Inputs, q.Outputs) && slices.Equal(p.Outputs, q.Inputs))) {
		return
	}
	// A conjugated endpoint sends its outputs to the provider's inputs.
	if left != right && p.Conjugated {
		p.Inputs, p.Outputs = p.Outputs, p.Inputs
	}
	inputs, outputs := strings.Join(p.Inputs, ", "), strings.Join(p.Outputs, ", ")
	b.Gap = ""
	b.Behavior = "Accept " + inputs + " at " + left + " and expose " + outputs + " to its peer."
	c := Criterion{Source: source, Requirements: []string{p.Contract}, Condition: "Connect a controlled peer to " + left + " and exercise each declared input: " + inputs + ".", Expected: "The peer observes the declared outputs with their modelled types: " + outputs + "."}
	if left != right {
		b.Behavior = "Route " + inputs + " through " + source + " from " + left + " to " + right + " and return " + outputs + "."
		c.Condition = "Supply distinct values for " + inputs + " at " + left + " and for " + outputs + " at " + right + "."
		c.Expected = right + " receives the supplied input values and " + left + " receives the corresponding output values with the declared types."
	}
	b.Criteria = []Criterion{c}
}
