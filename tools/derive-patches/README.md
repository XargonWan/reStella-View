# derive-patches

Turns the user's English translated ROMs (the `tr_*` manifests) into BPS patches against our catalog dump of the
Japanese original, so a user who has only the original gets the English version (prepare-time patch + output hash
check in both clients). No `flips`/`beat` needed: `bps_encode.py` is a small stdlib encoder.

```sh
uv run python tools/derive-patches/derive.py OUT ROM_DIR...    # OUT/<tr id>.bps + OUT/report.json, each checked with the launcher applier
uv run python tools/derive-patches/analyze.py OUT ROM_DIR...   # what the new (TargetRead) bytes are: size, entropy, found in other ROMs
```

Encoder rule: unchanged bytes are SourceRead, every match of 8+ bytes with the original is a SourceCopy and with the
already written output a TargetCopy; only bytes found in neither are TargetRead. Run `analyze.py` before bundling:
a patch whose new data is large and not plainly the translator's (text, font, a few graphics) is excluded
(docs/wiki/Translation-patches.md, game-data rule). MSU-1 `.msu`/`.pcm` companions are not patchable: they stay
user-provided. Bundling (station/translation-patches/<id>/ with LICENSE-NOTICE.md, client copies named
`<sha256>.bps`, `patches[]` in the `tr_*` manifest, an entry in `station/translation-patches.yml`) follows the same
rules as third-party patches.
