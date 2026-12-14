package sourcepublication

import (
	"slices"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func validReplyText(reply contracts.SourceGenerationReply) bool {
	// The Go JSON encoder would replace invalid UTF-8 before hashing.
	if reply.ReplyLanguage != nil && !utf8.ValidString(*reply.ReplyLanguage) {
		return false
	}
	for _, file := range reply.Files {
		if !utf8.ValidString(file.Path) || !utf8.ValidString(file.Contents) {
			return false
		}
	}
	for _, messages := range [][]string{
		reply.ReturnedFiles, reply.RemainingImplementation, reply.AffectedParts,
		reply.UnresolvedDependencies, reply.Blockers,
	} {
		if slices.ContainsFunc(messages, func(text string) bool { return !utf8.ValidString(text) }) {
			return false
		}
	}
	return true
}
