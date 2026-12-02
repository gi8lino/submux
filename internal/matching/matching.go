// Package matching assigns each subtitle to at most one video.
package matching

import (
	"path/filepath"
	"strings"

	"github.com/gi8lino/submux/internal/discovery"
	"github.com/gi8lino/submux/internal/pathutil"
)

// Job describes a video and its uniquely assigned subtitles.
type Job struct {
	// Video is the video path relative to the release root.
	Video string
	// Subtitles contains the sidecars assigned to Video.
	Subtitles []discovery.Subtitle
}

// Plan describes all video assignments and any unassigned subtitles.
type Plan struct {
	// Jobs contains each discovered video and its assigned subtitles.
	Jobs []Job
	// Unmatched contains subtitles that could not be assigned unambiguously.
	Unmatched []discovery.Subtitle
}

const unmatched = -1

// Build computes the entire assignment before any mutation.
func Build(inv discovery.Inventory) Plan {
	var p Plan
	for _, video := range inv.Videos {
		p.Jobs = append(p.Jobs, Job{Video: video})
	}

	for _, sub := range inv.Subtitles {
		i := match(sub.Path, inv.Videos)
		if i == unmatched {
			p.Unmatched = append(p.Unmatched, sub)
			continue
		}
		p.Jobs[i].Subtitles = append(p.Jobs[i].Subtitles, sub)
	}

	return p
}

// match returns the unique video candidate, or unmatched for ambiguous input.
func match(sub string, videos []string) int {
	id, valid := episode(sub)
	if !valid {
		return unmatched
	}

	candidates := filenameMatches(sub, id, videos)
	if len(candidates) > 0 {
		return unique(candidates)
	}

	// An explicit episode must never fall back to a different episode.
	if id != "" {
		return unique(episodeMatches(id, videos))
	}
	return directoryMatch(sub, videos)
}

// filenameMatches finds episode-compatible videos with matching stems.
func filenameMatches(sub, id string, videos []string) []int {
	var candidates []int
	stem := pathutil.Stem(sub)
	for i, video := range videos {
		if !compatibleEpisode(id, video) {
			continue
		}
		if matchesStem(stem, pathutil.Stem(video)) {
			candidates = append(candidates, i)
		}
	}
	return candidates
}

// matchesStem reports whether a subtitle stem matches a video stem.
func matchesStem(sub, video string) bool {
	suffix, ok := strings.CutPrefix(sub, video)
	if !ok {
		return false
	}

	return suffix == "" || strings.ContainsRune("._-", rune(suffix[0]))
}

// episodeMatches finds videos with the specified episode identifier.
func episodeMatches(id string, videos []string) []int {
	var candidates []int

	for i, video := range videos {
		if vid, ok := episode(video); ok && vid == id {
			candidates = append(candidates, i)
		}
	}

	return candidates
}

// directoryMatch walks ancestors until it finds a video or an ambiguity.
func directoryMatch(sub string, videos []string) int {
	for dir := filepath.Dir(sub); ; dir = filepath.Dir(dir) {
		candidates := videosWithin(dir, videos)
		if len(candidates) > 0 {
			i := unique(candidates)
			if !validCandidate(i, videos) {
				return unmatched
			}
			return i
		}

		if dir == "." || dir == filepath.Dir(dir) {
			return unmatched
		}
	}
}

// videosWithin finds videos below the supplied directory.
func videosWithin(dir string, videos []string) []int {
	var candidates []int
	for i, video := range videos {
		if pathutil.Within(video, dir) {
			candidates = append(candidates, i)
		}
	}

	return candidates
}

// unique returns the sole candidate or unmatched.
func unique(candidates []int) int {
	if len(candidates) != 1 {
		return unmatched
	}

	return candidates[0]
}

// validCandidate reports whether i identifies a video with an unambiguous episode ID.
func validCandidate(i int, videos []string) bool {
	return i != unmatched && compatibleEpisode("", videos[i])
}
