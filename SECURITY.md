# Security and release integrity

## Validated Phase 6B Windows distribution

The following results were observed on VirusTotal on 2026-12-11. They are historical observations, not a safety certification; the live results may change.

| Artifact | Observed result | Report |
| --- | --- | --- |
| Windows ZIP (updated multilingual README) | 2/64 detections | [VirusTotal](https://www.virustotal.com/gui/file/45b1e56bdbd36d09bee6c5fae99345ce6d265bf51d2abdb84d0f7e0ce7cb0e6a) |
| BB2-LiveSync.exe | 3/68 detections | [VirusTotal](https://www.virustotal.com/gui/file/e50f92632326e8ce814efa0312cdd5662577b1e56985fd85ac7397c10cfdeec1) |

SHA-256 of the exact distributed ZIP:

```
45b1e56bdbd36d09bee6c5fae99345ce6d265bf51d2abdb84d0f7e0ce7cb0e6a
```

SHA-256 of the executable:

```
e50f92632326e8ce814efa0312cdd5662577b1e56985fd85ac7397c10cfdeec1
```

The application uses Windows process query and read permissions to inspect emulator RAM, a local HTTP server and a native Windows pairing prompt. The executable is unsigned. The generic antivirus detections may be false positives, but this has not been confirmed by the vendors. Do not disable your antivirus to run the application. Review the source and build instructions if you prefer to compile it yourself.

The release ZIP must remain byte-for-byte unchanged for its SHA-256 and report to identify it. The SECURITY.txt inside that archive predates the latest scan; this page records the newer observed results without repackaging the release.

For a suspected vulnerability, contact the maintainer privately through the documentation project's usual support channel. Do not post pairing tokens, private saves, or raw RAM captures publicly.
