package modeladapter

import (
	"encoding/json"
	"errors"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func reviewExpectations(f *bc.SelectedModelEvidence, elements []apiElement, index map[string]apiElement, selected map[string]bool) error {
	seen := map[string]bool{}
	for _, e := range elements {
		if e.Type != "MetadataUsage" || !selected[e.ID] || index[e.MetadataDefinition.ID].QualifiedName != "SysengUC07ReviewEvidenceInterface::ReviewExpectations" {
			continue
		}
		var targets []apiReference
		if json.Unmarshal(e.AnnotatedElement, &targets) != nil || len(targets) != 1 || targets[0] != e.Owner || seen[e.Owner.ID] || index[index[e.Owner.ID].Owner.ID].Type != "Namespace" {
			return errors.New("invalid review expectations owner")
		}
		seen[e.Owner.ID] = true
		attrs := map[string]bool{}
		for _, child := range e.OwnedRelationship {
			attr := index[index[child.ID].OwnedMemberElement.ID]
			if attr.Name != "expectedDesign" && attr.Name != "expectedLinks" {
				continue
			}
			value := literalStringMembership(attr, index)
			if attrs[attr.Name] || !value.Complete {
				return errors.New("invalid review expectation list")
			}
			attrs[attr.Name] = true
			if attr.Name == "expectedDesign" {
				f.ExpectedDesign = append(f.ExpectedDesign, value.Entries...)
			} else {
				f.ExpectedLinks = append(f.ExpectedLinks, value.Entries...)
			}
		}
		if len(attrs) != 2 {
			return errors.New("missing review expectation list")
		}
	}
	return nil
}

func reviewCategory(m *bc.ReviewMaterial, e apiElement) *modelvalue.List[string] {
	switch e.Type {
	case "PartDefinition", "PartUsage", "ConnectionDefinition", "ConnectionUsage":
		return &m.Architecture
	case "PortDefinition", "PortUsage", "InterfaceDefinition", "InterfaceUsage":
		return &m.Interfaces
	case "ConcernDefinition", "ConcernUsage":
		return &m.Needs
	case "RequirementDefinition", "RequirementUsage":
		return &m.Requirements
	case "ConstraintDefinition", "ConstraintUsage":
		return &m.Constraints
	}
	return nil
}

func reviewMaterial(elements []apiElement, index map[string]apiElement, selected map[string]bool) bc.ReviewMaterial {
	var m bc.ReviewMaterial
	link := func(from, to apiReference) {
		a, b := index[from.ID], index[to.ID]
		design, criterion := reviewCategory(&m, a), reviewCategory(&m, b)
		if a.QualifiedName == "" || b.QualifiedName == "" || a.IsLibraryElement || b.IsLibraryElement {
			return
		}
		if design != &m.Architecture && design != &m.Interfaces || criterion != &m.Needs && criterion != &m.Requirements && criterion != &m.Constraints {
			return
		}
		selected[a.ID], selected[b.ID] = true, true
		m.EstablishedLinks = append(m.EstablishedLinks, a.QualifiedName+" -> "+b.QualifiedName)
	}
	for _, e := range elements {
		if !selected[e.ID] {
			continue
		}
		switch e.Type {
		case "Dependency":
			for _, a := range e.Client {
				for _, b := range e.Supplier {
					link(a, b)
				}
			}
		case "SatisfyRequirementUsage":
			if !e.IsNegated {
				for _, r := range e.OwnedRelationship {
					rel := index[r.ID]
					if rel.Type == "ReferenceSubsetting" && rel.Specific.ID == e.ID {
						link(e.Subject, rel.General)
					}
				}
			}
		}
	}
	for _, e := range elements {
		if !selected[e.ID] || e.QualifiedName == "" || e.IsLibraryElement {
			continue
		}
		if list := reviewCategory(&m, e); list != nil {
			*list = append(*list, e.QualifiedName)
		}
	}
	for _, l := range []*modelvalue.List[string]{&m.Architecture, &m.Interfaces, &m.Needs, &m.Requirements, &m.Constraints, &m.EstablishedLinks} {
		slices.Sort(*l)
		*l = slices.Compact(*l)
	}
	return m
}

// Follow resolved public imports only for review material. Trace identities
// and review expectations remain bound to the selected document.
func includeReviewImports(elements []apiElement, index map[string]apiElement, selected map[string]bool) {
	children := make(map[string][]string)
	var pending []string
	for _, e := range elements {
		if e.IsLibraryElement {
			continue
		}
		children[e.Owner.ID] = append(children[e.Owner.ID], e.ID)
		if selected[e.ID] && e.Visibility == "public" {
			pending = append(pending, e.ID)
		}
	}
	for len(pending) > 0 {
		id := pending[0]
		pending = pending[1:]
		e := index[id]
		target := ""
		if e.Visibility == "public" {
			switch e.Type {
			case "MembershipImport":
				target = index[e.ImportedMembership.ID].MemberElement.ID
			case "NamespaceImport":
				target = e.ImportedNamespace.ID
			}
		}
		if imported, ok := index[target]; ok && !imported.IsLibraryElement && !selected[target] {
			selected[target] = true
			pending = append(pending, target)
		}
		for _, child := range children[id] {
			if !selected[child] {
				selected[child] = true
				pending = append(pending, child)
			}
		}
	}
}
