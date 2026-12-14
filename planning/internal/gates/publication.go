package gates

type merge struct {
	Traceability  check  `json:"traceability"`
	Integration   check  `json:"integration"`
	Qualification check  `json:"qualification"`
	Review        review `json:"review"`
}

type release struct {
	Production check `json:"production"`
	Platform   check `json:"platform"`
}

func validateMerge(value *merge) error {
	if err := validateCheck("merge traceability", value.Traceability); err != nil {
		return err
	}
	if err := validateCheck("merge integration", value.Integration); err != nil {
		return err
	}
	if err := validateCheck("merge qualification", value.Qualification); err != nil {
		return err
	}
	return validateReview("merge", value.Review)
}

func validateRelease(value *release) error {
	if err := validateCheck("release production", value.Production); err != nil {
		return err
	}
	return validateCheck("release platform", value.Platform)
}
