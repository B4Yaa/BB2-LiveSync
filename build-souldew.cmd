@echo off
cd /d "%~dp0"
set CGO_ENABLED=0
go build -trimpath -buildvcs=false -o BB2-SoulDew-Diagnostic.exe souldew_diagnostic_windows.go process_windows.go locator.go decode.go battle.go pc_empty_marker.go
exit /b %errorlevel%
