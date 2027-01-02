# Security and release integrity

## BB2 1.1.1 • Windows x64

SHA-256 of BB2-LiveSync-Windows.zip: `0799e8c443aa6bf75b6060a9a54c6e7be773df174204ff1a761a910e1f199036`

SHA-256 of BB2-LiveSync.exe: `6938a18502473cbdc43864154a8cef5ded5e1747f55396755d773a445083e3a6`

Unsigned Windows build cross-compiled with Go 1.27.5 on Linux. The packaged executable was checked byte for byte. Go tests passed with synthetic data and a mapped English ARM9 and battle overlay. No Windows play session or antivirus scan has been verified for this build. Keep antivirus protection enabled. File-based Auto-Sync remains available.

## Previous release • Faster Live Sync and experimental battle tracking — Windows x64

SHA-256 of BB2-LiveSync-Windows.zip: `793a132ca743c008cd10c307a11f99e51de72dd2c580e5b5b917482bdc2f435e`

SHA-256 of BB2-LiveSync.exe: `9859f3c201cf6687d83b7d39cf76429d62b0aaf5c6bfde30e0fdd997851b1eed`

Built on Windows with Go 1.27.5. This executable is unsigned. No VirusTotal results have been verified for these files. Keep antivirus protection enabled. Auto Sync remains available without the executable.

## RC2 preview for BB2 v1.1.0 — Windows x64

The RC2 test package differs from the earlier v1.1.0 download. Its unsigned executable was cross-compiled on Linux with Go 1.27.5. We verified that the executable inside the ZIP matches the separately scanned file byte for byte.

VirusTotal results observed on 2026-12-28

| File | Detections | Vendors and labels |
| --- | --- | --- |
| [BB2-LiveSync-Windows.zip](https://www.virustotal.com/gui/file/de705ef84ed39f98cf109fab6f5c50327cf679c68d92f729e6e2999a40a72783/detection) | 1/68 | Bkav Pro `W32.Malware.8CA88EDF` |
| [BB2-LiveSync.exe](https://www.virustotal.com/gui/file/69d8a051fcd4e0e93c222892f89bdeaea9041970916600f3d29abf5cc0fdb3e2/detection) | 2/70 | Bkav Pro `W32.Malware.8CA88EDF` and Symantec `ML.Attribute.HighConfidence` |

SHA-256 of BB2-LiveSync-Windows.zip: `de705ef84ed39f98cf109fab6f5c50327cf679c68d92f729e6e2999a40a72783`

SHA-256 of BB2-LiveSync.exe: `69d8a051fcd4e0e93c222892f89bdeaea9041970916600f3d29abf5cc0fdb3e2`

The maintainer suspects false positives. This has not been independently confirmed. Results may change over time.

## Previous release — SoulDew support and Black Tower / White Treehollow tracking — Windows x64

SHA-256 of BB2-LiveSync-Windows.zip: `54b192967500e716094cc7357c4526dd67c67015f84307f2a759a95229ebb0af`

SHA-256 of BB2-LiveSync.exe: `39a0b283d04975832fbbfa7fa62658d78177b5aa99a5333ffd188393c0e13841`

Built on Windows with Go 1.27.5. This executable is unsigned. The maintainer observed these VirusTotal results on 2026-12-20.

| File | Detections | Report |
| --- | --- | --- |
| BB2-LiveSync-Windows.zip | 0/67 | [View ZIP report](https://www.virustotal.com/gui/file/54b192967500e716094cc7357c4526dd67c67015f84307f2a759a95229ebb0af) |
| BB2-LiveSync.exe | 1/69 | [View executable report](https://www.virustotal.com/gui/file/39a0b283d04975832fbbfa7fa62658d78177b5aa99a5333ffd188393c0e13841) |

One vendor flagged the executable. We have not confirmed whether this is a false positive. The ZIP result does not guarantee that the executable is safe. Results can change over time.

Keep antivirus protection enabled. Auto Sync remains available without the executable.

## Previous release — Living Dex update — BB2 v1.0.10 / v1.1.0 Windows beta

VirusTotal results observed by the maintainer on 2026-12-15 (not a safety certification; live results may change):

| Artifact | Observed result | Report |
| --- | --- | --- |
| Exact Windows ZIP | 0/66 detections | [VirusTotal](https://www.virustotal.com/gui/file/81f08cdd55552e175cccb92fb3c191ac0c2dda80977901dd92a06bb37bcaefac) |
| BB2-LiveSync.exe | 2/68 detections | [VirusTotal](https://www.virustotal.com/gui/file/01dd36d3669b6545185ba6017326189a4cca1a4568e7f8790d976a7170dc6172) |

SHA-256 of exact ZIP: `81f08cdd55552e175cccb92fb3c191ac0c2dda80977901dd92a06bb37bcaefac`

SHA-256 of executable: `01dd36d3669b6545185ba6017326189a4cca1a4568e7f8790d976a7170dc6172`

The executable was built on Windows using Go 1.27.5 and the build settings in [README.md](README.md), then tested by the maintainer in-game. Independent byte-for-byte reproduction of this new build has not yet been verified. The exact scanned ZIP is distributed without repackaging.

The application uses Windows process query and read permissions to inspect emulator RAM, a local HTTP server bound to 127.0.0.1 and explicit Windows pairing consent. It is unsigned. The two executable detections have not been independently established as false positives. A zero-detection ZIP does not certify the executable as safe. Do not disable your antivirus or ignore its warnings. Auto Sync is an alternative that does not require the executable.

## Previous release — historical results (2026-12-13)

- Windows ZIP: [2/66 detections](https://www.virustotal.com/gui/file/5eab9fc73401f908f20aba22c55a5b4a267f742f22523a2f2bdb77c4005e2ef5).
- Executable: [3/69 detections](https://www.virustotal.com/gui/file/bd8ab16086509f1776a2e3e5da3398bbfff0002ff7fcbcae1a9634582b11ccb1).
- A Microsoft review was initiated for the previous executable; no false-positive determination was verified.

For suspected vulnerabilities, contact the maintainer privately through the documentation project's usual support channel. Do not publish pairing tokens, private saves, ROMs or RAM dumps.
