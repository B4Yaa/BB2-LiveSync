# BB2 Live Sync

A read-only Windows companion for the Pokémon Boundless Black 2 documentation. It synchronizes game progress directly from melonDS or DeSmuME without requiring an in-game save.

**Documentation:** https://b4yaa.github.io/boundless-black-2/docs/profile/

## Download and use

Download the Windows x64 ZIP from the documentation, extract it, start your emulator and launch `BB2-LiveSync.exe`. In the documentation's Profile, select **Get code** and approve the Windows confirmation. No manual code, Lua installation or Python installation is required. To stop the companion, right-click the BB2 Live Sync icon in the Windows notification area (check hidden icons) and choose Quit. `Stop-LiveSync.bat` remains a fallback.

For local documentation development at `http://127.0.0.1:8000`, use `Start-Preview.bat` or `Start-Preview.vbs` instead. The optional local diagnostic interface is at `http://127.0.0.1:8765/`.

## Features and limitations

- Automatic detection of melonDS and DeSmuME; melonDS tested with and without JIT.
- Live Pokédex, trainer, item, party, PC storage (up to 40 boxes), badge and story progression data.
- Read-only process memory access; no game memory writes or native autosave.
- Local HTTP service bound to `127.0.0.1:8765`; documentation pairing requires explicit Windows consent. The pairing token is kept in memory.
- Designed for BB2 v1.0.10. French ROM tested in-game; English native layout checked. Italian and Spanish ROM compatibility remains unverified. Extended TM acquisition and public HTTPS integration still need in-game/browser validation. Playtime can lag behind gameplay, and save-state rollback detection is heuristic.
- Windows x64 binary is unsigned. See [SECURITY.md](SECURITY.md) for hashes and the actual antivirus results.

## Build from source

The Phase 6C candidate binary was built using **Go 1.23.2**. The project uses only the Go standard library; browser assets are embedded. From the repository root in PowerShell:

```powershell
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:GOAMD64 = 'v1'
go build -trimpath -buildvcs=false -ldflags '-s -w -H=windowsgui' -o BB2-LiveSync.exe .
Get-FileHash -Algorithm SHA256 .\BB2-LiveSync.exe
```

Expected SHA-256 for the Phase 6C candidate:

```
6361d284c89730e36d8eace27034a4d82bfa61bc1058cbf8c391b018eb1164bb
```

The command above reproduced the distributed executable byte-for-byte in a Linux build environment using Go 1.23.2. Different Go versions or build settings may produce different hashes.

## Tests

Run `go test -v ./...` from the repository root. Tests that require real RAM fixtures skip when the environment variables `BB2_TEST_RAM` and `BB2_TEST_EXTENDED_RAM` are absent. The original regression fixtures contain private game data and are intentionally not distributed. Those tests use specific reference snapshots, not arbitrary RAM captures. All 14 Linux tests passed with the original fixtures using `go test -race -v ./...` on Linux. The Windows-specific ABI test compiles for Windows x64; the notification icon and context menu were observed on Windows by the maintainer; quitting through the menu has not yet been explicitly confirmed.

## Source layout

- `main.go`, `pairing.go`, `consent_*.go`: local service and pairing.
- `process_*.go`, `locator.go`: emulator process access and RAM discovery.
- `decode.go`: BB2 memory decoding.
- `tray_*.go`, `assets/tray.ico`: native Windows notification icon and quit menu.
- `capture.go`: explicit local diagnostic RAM capture.
- `assets/`: embedded diagnostic interface and game-data decoders.
- `*_test.go`: regression tests.

This repository is for the companion application; the main documentation is maintained separately. Pokémon and related names belong to their respective owners. The project is unofficial. No ROM, private save or RAM dump is included.
