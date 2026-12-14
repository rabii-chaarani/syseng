package repositoryAdapter

func (input *MaterializedModelInput) hasOwnedRootIdentity() bool {
	return input.root != nil && input.parentRoot != nil && input.rootName != "" && input.rootPath != "" &&
		input.SnapshotRoot == input.rootPath && input.rootIdentity != nil && input.parentIdentity != nil
}
