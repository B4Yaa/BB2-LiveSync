# BB2 Live Sync

A read-only Windows companion for the Pokémon Boundless Black 2 documentation. It synchronizes game progress directly from melonDS, DeSmuME or SoulDew without requiring an in-game save.

**Documentation:** https://b4yaa.github.io/boundless-black-2/docs/profile/

## BB2 v1.1.1
Update both the documentation and the Windows app. The English v1.1.1 profile was checked against the mapped ARM9 autoload and battle overlay 167, with synthetic progression data. The emulator, translated ROMs and real v1.1.1 saves still need in-game testing. If detection fails, use the file-based Auto-Sync option.

## Download and use

Download the Windows x64 ZIP from the documentation, extract it, start your emulator and launch `BB2-LiveSync.exe`. In the documentation's Profile, select **Get code** and approve the Windows confirmation. No manual code, Lua installation or Python installation is required. To stop the companion, use Quit in the notification-area icon menu or run `Stop-LiveSync.bat`.

For local documentation development at `http://127.0.0.1:8000`, use `Start-Preview.bat` or `Start-Preview.vbs` instead. The optional local diagnostic interface is at `http://127.0.0.1:8765/`.

## Features and limitations

- The guide requests updates as soon as the game state changes. Unchanged PC records are reused. Older clients can still request full snapshots.
- Experimental battle tracking for the calculator includes both teams, active Pokémon, HP, PP, stats, stat stages and major status conditions in supported battles. The v1.1.0 and v1.1.1 reader also reports Taunt, Yawn, Heal Block and Leech Seed. Move predictions and inferred field effects are estimates.
- To update, quit the previous companion in the notification area, download the latest Windows ZIP from the Profile, extract it and start the new executable.

- Automatic detection of SoulDew (retrohost.exe with melondsds_libretro.dll), melonDS and DeSmuME. SoulDew tested in-game with French BB2 v1.1.0 on Windows. Windows tests passed with private fixtures skipped. melonDS tested with and without JIT.
- BB2 v1.1.0 and v1.1.1 facility tracking includes separate Black Tower and White Treehollow records, the challenge floor and temporary trainer slots. A new challenge replaces the previous slots. Only boss clears count toward overall trainer progress.
- Live Pokédex, trainer, item, party, PC storage (up to 40 boxes), badge and story progression data.
- Real-time Living Dex progress from the current party and PC storage, validated on BB2 v1.1.0 with DeSmuME-Speed.
- Read-only process memory access; no game memory writes or native autosave.
- Local HTTP service bound to `127.0.0.1:8765`; documentation pairing requires explicit Windows consent. The pairing token is kept in memory.
- Separate profiles cover v1.0.10 (24 extra TMs), v1.1.0 and v1.1.1 (99 each). French v1.1.0 connection tested by the maintainer in melonDS on Windows; both layouts tested on recorded RAM snapshots. Other ROM language layouts and v1.1.0 DeSmuME runtime compatibility have not been independently validated. Playtime can lag behind gameplay, and save-state rollback detection is heuristic.
- Windows x64 binary is unsigned. See [SECURITY.md](SECURITY.md) for hashes and release notes.

## Build from source

The published binary was built using **Go 1.27.5**. The project uses only the Go standard library; browser assets are embedded. From the repository root in PowerShell:

```powershell
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:GOAMD64 = 'v1'
go build -trimpath -buildvcs=false -ldflags '-s -w -H=windowsgui' -o BB2-LiveSync.exe .
Get-FileHash -Algorithm SHA256 .\BB2-LiveSync.exe
```

Expected SHA-256 for this release:

```
6938a18502473cbdc43864154a8cef5ded5e1747f55396755d773a445083e3a6
```

The current executable was cross-compiled for Windows from Linux using Go 1.27.5. Windows runtime validation is pending. Independent byte-for-byte reproduction of this build has not yet been verified. Different Go versions or build settings may produce different hashes.

## Tests

Run `go test -v ./...` from the repository root. Tests that require real RAM fixtures skip when the environment variables `BB2_TEST_RAM`, `BB2_TEST_EXTENDED_RAM`, `BB2_TEST_110_RAM` and `BB2_TEST_110_RAM2` or `BB2_LIVING_RAM` are absent. The original regression fixtures contain private game data and are intentionally not distributed. Those tests use specific reference snapshots, not arbitrary RAM captures. For this build, 24 top-level tests passed on Windows. The separate Living Dex capture test was skipped because its fixture was unavailable.

## Source layout

- `main.go`, `pairing.go`, `consent_*.go`: local service and pairing.
- `process_*.go`, `locator.go`: emulator process access and RAM discovery.
- `decode.go`, `battle.go` — BB2 memory decoding and battle state.
- `capture.go`: explicit local diagnostic RAM capture.
- `assets/`: embedded diagnostic interface and game-data decoders.
- `*_test.go`: regression tests.

This repository is for the companion application; the main documentation is maintained separately. Pokémon and related names belong to their respective owners. The project is unofficial. No ROM, private save or RAM dump is included.
