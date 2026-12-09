package artifactgeneration

type sourcePortableCycleSearch struct {
	state     map[*sourcePortableDeclaration]uint8
	positions map[*sourcePortableDeclaration]int
	stack     []*sourcePortableDeclaration
	cyclic    map[*sourcePortableDeclaration]struct{}
}
