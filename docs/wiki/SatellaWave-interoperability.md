# SatellaWave interoperability

SatellaWave is a supported editorial workflow, not merely a preview tool. Automation must remain optional.

## Required round trip

Export a selected variant and explicit UTC broadcast instant to SatellaWave repository XML; open, edit and save in upstream SatellaWave; import the edited XML into reStella as a reviewable metadata patch; validate and preview; publish only after explicit approval. Preserve native channel numbers, LCI, timeouts, directory purpose, folder type and ID, mugshots, NPC flags, messages, item IDs, prices, usage and one-use flags, file reception windows and flags. Match local file references against catalog hashes; never publish local paths or payloads. Unknown or unsupported channels must be reported, never silently dropped.

SatellaWave XML represents a broadcast snapshot, not a weekly calendar. A separate reStella metadata sidecar must carry UTC validity, variant, stable catalog IDs, recurring rules, historical provenance, dialogue rotation and event priority. The sidecar is not an upstream SatellaWave extension. Import must explicitly report changes that cannot be represented in native XML, and distinguish a snapshot edit from a recurring rule edit. Do not infer recurrence from one snapshot.

## Current status

- Python snapshot XML writer exists for message, town, directory, file and shop item fields; upstream application round trip is unverified.
- No XML importer is currently implemented in that module.
- Weekly schedule import, timed dialogue edits and custom scripts require additional work.
- Native shop activation and emulator reception remain unverified.

## Acceptance criteria

Use synthetic files and fixtures saved by upstream SatellaWave. Test XML export/import/export semantic equality, edits to every supported field, malformed input, unknown channels, local path redaction, ambiguous catalog matches and both schedule variants. Disable external XML entities and reject unsafe file access. Add CLI preview/diff and explicit apply; no automatic publication from imported XML. Compare binary exports from both implementations using identical inputs. Document the upstream version tested and any unsupported fields with a concrete reason. Keep the existing automatic scheduler and allow manually curated schedules to override it explicitly.
