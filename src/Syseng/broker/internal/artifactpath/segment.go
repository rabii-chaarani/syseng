// Package artifactpath holds shared filesystem bounds for setup artifacts.
package artifactpath

// MaxSegmentBytes includes the file extension. Both projections use ASCII
// names and must fit the supported filesystems' single-component limit.
const MaxSegmentBytes = 255
