package repositoryAdapter

func hasWindowsDrivePrefix(relativePath string) bool {
	return len(relativePath) >= 2 &&
		((relativePath[0] >= 'a' && relativePath[0] <= 'z') || (relativePath[0] >= 'A' && relativePath[0] <= 'Z')) &&
		relativePath[1] == ':'
}
