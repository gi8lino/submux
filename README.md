# submux

A lightweight CLI that embeds external subtitles into videos using MKVToolNix. Supports movies, season packs and nested release directories, with native SABnzbd integration.

## Quick start

```sh
submux merge /downloads/complete/Release --dry-run
submux merge /downloads/complete/Release --destination /tv
```

## Installation

Download the Linux AMD64 or ARM64 archive from [GitHub Releases](https://github.com/gi8lino/submux/releases), extract `submux` and make it executable. Install [MKVToolNix](https://mkvtoolnix.download/) so `mkvmerge` is available in the same environment.

Alternatively, build from source with Go 1.27.4 or newer:

```sh
make build
# Cross-compile for a Linux AMD64 container:
make build GOOS=linux GOARCH=amd64
```

The binary is written to `build/submux`. The optional container image includes MKVToolNix:

```sh
docker run --rm -v /downloads:/downloads -v /tv:/tv \
  ghcr.io/gi8lino/submux:latest merge /downloads/Release --destination /tv
```

### SABnzbd

Copy the Linux binary into SABnzbd's configured scripts directory, make it executable and select `submux` for the desired category. Install `mkvmerge` inside the SABnzbd container. No wrapper script is required: submux detects `SAB_VERSION` and uses the job environment automatically.

## Configuration

Set options using CLI flags or `SUBMUX__` environment variables. Flags take precedence. The destination must exist; an empty destination leaves the release in place.

```yaml
env:
  - name: SUBMUX__DESTINATION
    value: /tv
  - name: SUBMUX__REMOVE_SUBTITLES
    value: "true"
```

| Flag                            | Default    | Description                                    |
| ------------------------------- | ---------- | ---------------------------------------------- |
| `--destination`                 | empty      | Move the release to this directory.            |
| `--mkvmerge`                    | `mkvmerge` | Executable path, validated during CLI parsing. |
| `--dry-run`                     | `false`    | Preview without changing files.                |
| `--remove-subtitles`            | `true`     | Delete successfully merged subtitles.          |
| `--remove-empty-dirs`           | `true`     | Prune empty subtitle directories.              |
| `--fail-on-unmatched-subtitles` | `false`    | Reject unmatched subtitles before muxing.      |
| `--detect-subtitle-language`    | `true`     | Detect language from filenames.                |
| `--detect-forced-subtitles`     | `true`     | Detect forced tracks.                          |
| `--detect-sdh-subtitles`        | `true`     | Detect hearing-impaired tracks.                |
| `--default-subtitle-track`      | `false`    | Mark new subtitle tracks as default.           |
| `--allow-mux-warnings`          | `false`    | Accept mkvmerge exit code 1.                   |
| `--log-format`                  | `text`     | Text or JSON logging.                          |
| `--debug`                       | `false`    | Enable debug logging.                          |

Run `submux merge --help` or `submux sabnzbd --help` for all options. `mkvmerge` must be available even for dry runs and jobs without subtitles.

## How it works

1. Recursively discover MKV, MP4 and AVI videos and SRT, ASS, SSA, SUP and VobSub subtitles, ignoring samples.
2. Match subtitles by filename, episode identifier or nearest unambiguous directory; preserve unmatched subtitles by default.
3. Remux matched videos to MKV without re-encoding, replace originals only after successful muxing and optionally remove embedded sidecars.
4. Move the complete release to the configured destination, preserving its directory structure. Releases without subtitles are moved unchanged; releases without videos and unsuccessful SABnzbd jobs are skipped.

Existing destinations are rejected. Use `--dry-run` for unfamiliar releases. Interrupted transactions may require manual recovery; inspect originals and sidecars before deleting `.submux-*` markers or stale `*.submux-lock` directories. Keeping sidecars can cause duplicate tracks when reprocessing a release.

## License

Licensed under the [Apache License, Version 2.0](LICENSE).
