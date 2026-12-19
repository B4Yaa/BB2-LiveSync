# BB2 Live Sync

A read-only Windows companion for the Pokémon Boundless Black 2 documentation. It synchronizes game progress directly from melonDS, DeSmuME or SoulDew without requiring an in-game save.

**Documentation:** https://b4yaa.github.io/boundless-black-2/docs/profile/

## Download and use

Download the Windows x64 ZIP from the documentation, extract it, start your emulator and launch `BB2-LiveSync.exe`. In the documentation's Profile, select **Get code** and approve the Windows confirmation. No manual code, Lua installation or Python installation is required. To stop the companion, use Quit in the notification-area icon menu or run `Stop-LiveSync.bat`.

For local documentation development at `http://127.0.0.1:8000`, use `Start-Preview.bat` or `Start-Preview.vbs` instead. The optional local diagnostic interface is at `http://127.0.0.1:8765/`.

## Features and limitations

- Automatic detection of SoulDew (retrohost.exe with melondsds_libretro.dll), melonDS and DeSmuME. SoulDew tested in-game with French BB2 v1.1.0 on Windows. Windows tests passed with private fixtures skipped. melonDS tested with and without JIT.
- BB2 v1.1.0 facility tracking includes separate Black Tower and White Treehollow records, the challenge floor and temporary trainer slots. A new challenge replaces the previous slots. Only boss clears count toward overall trainer progress.
- Live Pokédex, trainer, item, party, PC storage (up to 40 boxes), badge and story progression data.
- Real-time Living Dex progress from the current party and PC storage, validated on BB2 v1.1.0 with DeSmuME-Speed.
- Read-only process memory access; no game memory writes or native autosave.
- Local HTTP service bound to `127.0.0.1:8765`; documentation pairing requires explicit Windows consent. The pairing token is kept in memory.
- Supports BB2 v1.0.10 and v1.1.0 through separate automatically detected memory layouts (24 and 99 additional TMs respectively). French v1.1.0 connection tested by the maintainer in melonDS on Windows; both layouts tested on recorded RAM snapshots. Other ROM language layouts and v1.1.0 DeSmuME runtime compatibility have not been independently validated. Advanced in-battle data is not exposed for v1.1.0 until validated. Playtime can lag behind gameplay, and save-state rollback detection is heuristic.
- Windows x64 binary is unsigned. See [SECURITY.md](SECURITY.md) for hashes and release notes.

## Build from source

The validated binary was built using **Go 1.25.14**. The project uses only the Go standard library; browser assets are embedded. From the repository root in PowerShell:

```powershell
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:GOAMD64 = 'v1'
go build -trimpath -buildvcs=false -ldflags '-s -w -H=windowsgui' -o BB2-LiveSync.exe .
Get-FileHash -Algorithm SHA256 .\BB2-LiveSync.exe
```

Expected SHA-256 for the validated release:

```
036a14777b67934e3ad7cda3143c1010dbd8d2afb5ca2f1e592ccc7897fc222a
```

The current executable was built and tested on Windows with Go 1.25.14 using the settings above. Independent byte-for-byte reproduction of this build has not yet been verified. Different Go versions or build settings may produce different hashes.

## Tests

Run `go test -v ./...` from the repository root. Tests that require real RAM fixtures skip when the environment variables `BB2_TEST_RAM`, `BB2_TEST_EXTENDED_RAM`, `BB2_TEST_110_RAM` and `BB2_TEST_110_RAM2` or `BB2_LIVING_RAM` are absent. The original regression fixtures contain private game data and are intentionally not distributed. Those tests use specific reference snapshots, not arbitrary RAM captures. The previous release passed all 15 top-level tests with its matching fixtures on Linux with Go 1.23.2. For the Living Dex fix, all tests executed on Windows passed (private-fixture tests skipped); the maintainer also validated the real-time Living Dex in-game. The exact empty PC marker regression test passed.

## Source layout

- `main.go`, `pairing.go`, `consent_*.go`: local service and pairing.
- `process_*.go`, `locator.go`: emulator process access and RAM discovery.
- `decode.go`: BB2 memory decoding.
- `capture.go`: explicit local diagnostic RAM capture.
- `assets/`: embedded diagnostic interface and game-data decoders.
- `*_test.go`: regression tests.

This repository is for the companion application; the main documentation is maintained separately. Pokémon and related names belong to their respective owners. The project is unofficial. No ROM, private save or RAM dump is included.
