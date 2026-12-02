#!/usr/bin/env bash

set -euo pipefail

binary="$(realpath "${1:-build/submux}")"
root="$(mktemp -d)"

trap 'rm -rf -- "$root"' EXIT

# Prepare the test directories.
mkdir -p "$root/season" "$root/destination" "$root/movie/Subs"

# Verify that SABnzbd season packs without subtitles are moved unchanged.
printf 'original' >"$root/season/S03E01.mkv"
printf 'original' >"$root/season/S03E02.mkv"

SAB_VERSION=5.2 \
  SAB_COMPLETE_DIR="$root/season" \
  SAB_PP_STATUS=0 \
  SUBMUX__DESTINATION="$root/destination" \
  "$binary"

test ! -e "$root/season"
test "$(cat "$root/destination/season/S03E02.mkv")" = original

# Prepare a video with an external German subtitle.
ffmpeg -v error \
  -f lavfi \
  -i color=c=black:s=64x64:r=10 \
  -t 2 \
  -c:v mpeg4 \
  "$root/movie/Movie.mp4"

printf '1\n00:00:00,000 --> 00:00:01,000\nTest\n' \
  >"$root/movie/Subs/German.srt"

# Verify that dry-run preserves the original video.
"$binary" merge "$root/movie" --dry-run

test -f "$root/movie/Movie.mp4"

# Verify that remuxing replaces the video and removes the sidecar.
"$binary" merge "$root/movie"

test ! -e "$root/movie/Movie.mp4"
test ! -e "$root/movie/Subs/German.srt"

# Verify that the output contains a German subtitle track.
mkvmerge -J "$root/movie/Movie.mkv" | jq -e '
    .tracks | any(
        .type == "subtitles" and
        (.properties.language == "ger" or .properties.language == "deu")
    )
'
