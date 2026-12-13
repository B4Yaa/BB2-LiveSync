# Security and release integrity

## Dual-version Windows beta — BB2 v1.0.10 / v1.1.0

VirusTotal results observed by the maintainer on 2026-12-13 (not a safety certification; live results may change):

| Artifact | Observed result | Report |
| --- | --- | --- |
| Exact Windows ZIP | 2/66 detections | [VirusTotal](https://www.virustotal.com/gui/file/5eab9fc73401f908f20aba22c55a5b4a267f742f22523a2f2bdb77c4005e2ef5) |
| BB2-LiveSync.exe | 3/69 detections | [VirusTotal](https://www.virustotal.com/gui/file/bd8ab16086509f1776a2e3e5da3398bbfff0002ff7fcbcae1a9634582b11ccb1) |

Executable detections: Microsoft `Trojan:Win32/Wacatac.B!ml`, DeepInstinct `MALICIOUS`, Sangfor Engine Zero `Trojan.Win32.Save.a`. A Microsoft review has been initiated by the maintainer; no false-positive determination has been verified.

SHA-256 of exact ZIP: `5eab9fc73401f908f20aba22c55a5b4a267f742f22523a2f2bdb77c4005e2ef5`

SHA-256 of executable: `bd8ab16086509f1776a2e3e5da3398bbfff0002ff7fcbcae1a9634582b11ccb1`

The executable was reproduced byte-for-byte from this source using Go 1.23.2 and the build command in [README.md](README.md). The application uses Windows process query and read permissions to inspect emulator RAM, a local HTTP server bound to 127.0.0.1 and explicit Windows pairing consent. It is unsigned. The detection may be a false positive, but this is not established by the scan count or reproducible build. Do not disable your antivirus or ignore its warnings. Users can inspect the code and decide whether to run it; Auto Sync is an alternative that does not require the executable.

The release ZIP remains byte-for-byte unchanged to preserve its report and hash. SECURITY.txt inside it predates the scans; this page records the newer observed results without repackaging the release.

For suspected vulnerabilities, contact the maintainer privately through the documentation project's usual support channel. Do not publish pairing tokens, private saves, ROMs or RAM dumps.
