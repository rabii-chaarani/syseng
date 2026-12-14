package artifactgeneration

import (
	"maps"
	"path"
	"slices"
	"strings"
)

type sourceGoDirectoryGroup struct {
	directory string
	units     []*sourceGoUnit
	collides  bool
}

func sourceGoMarkDirectoryCollisions(units []*sourceGoUnit) {
	groups := make(map[string]*sourceGoDirectoryGroup)
	for _, unit := range units {
		if !unit.blocked {
			sourceGoGroupDirectories(groups, unit)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(groups)) {
		group := groups[name]
		if group.collides {
			for _, unit := range group.units {
				sourceGoBlockUnit(unit, "case-insensitive Go directory collision "+name)
			}
		}
	}
}

func sourceGoGroupDirectories(groups map[string]*sourceGoDirectoryGroup, unit *sourceGoUnit) {
	for directory := unit.directory; directory != "."; directory = path.Dir(directory) {
		key := strings.ToLower(directory)
		group := groups[key]
		if group == nil {
			group = &sourceGoDirectoryGroup{directory: directory}
			groups[key] = group
		}
		group.units = append(group.units, unit)
		group.collides = group.collides || group.directory != directory
	}
}
