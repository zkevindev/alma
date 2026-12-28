#!/bin/bash
# Reuse a matching local LAN build's backend, runtime and isolated profile.
set -euo pipefail
src=${1:?pass a local LAN .app}
out=${2:?pass a new output directory}
id=com.zkevindev.alma.lan
plist="$src/Contents/Info.plist"
[[ $(plutil -extract CFBundleIdentifier raw "$plist") == "$id" ]] || { echo "Expected a LAN build" >&2; exit 1; }
version=$(plutil -extract CFBundleShortVersionString raw "$plist")
exe=$(plutil -extract CFBundleExecutable raw "$plist")
[[ "$exe" == Alma || "$exe" == Asterion ]]
mkdir "$out"
app="$out/Asterion.app"
ditto "$src" "$app"
plist="$app/Contents/Info.plist"
# Security.framework resolves the login keychain relative to the GUI's HOME.
# Migrate the legacy isolated HOME to a backend-only setting in the new copy.
if profile=$(plutil -extract LSEnvironment.HOME raw "$plist" 2>/dev/null); then
    plutil -replace LSEnvironment.ASTERION_SERVER_HOME -string "$profile" "$plist"
    plutil -remove LSEnvironment.HOME "$plist"
fi
if [[ "$exe" == Alma ]]; then
    mv "$app/Contents/MacOS/Alma" "$app/Contents/MacOS/Asterion"
fi
for key in CFBundleDisplayName CFBundleName CFBundleExecutable; do
    plutil -replace "$key" -string Asterion "$plist"
done
for key in NSCalendarsFullAccessUsageDescription NSCalendarsUsageDescription NSLocalNetworkUsageDescription NSMicrophoneUsageDescription; do
    if msg=$(plutil -extract "$key" raw "$plist" 2>/dev/null); then
        plutil -replace "$key" -string "${msg/Alma/Asterion}" "$plist"
    fi
done
swift branding/asterion/icons.swift "$out"
iconutil -c icns "$out/AppIcon.iconset" -o "$app/Contents/Resources/AppIcon.icns"
go build -tags asterion -ldflags="-s -w -X github.com/egoist/mygo.packageIdentifier=$id -X github.com/egoist/mygo.packageVersion=$version" -o "$out/Asterion" .
install -m 755 "$out/Asterion" "$app/Contents/MacOS/Asterion"
codesign --force --sign - "$app"
codesign --verify --deep --strict "$app"
