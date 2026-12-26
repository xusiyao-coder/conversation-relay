#!/bin/zsh
set -eu
parent="$PWD"
stage="${RELAY_STAGE:-$PWD/work/DMG}"
app="$stage/对话接力.app"
contents="$app/Contents"
res="$contents/Resources"
mkdir -p "$contents/MacOS" "$res/Chrome" "$res/Web" src/build/mod output
cp src/Info.plist "$contents/"
cp src/Relay.icns "$res/"
cp src/Web/{app.js,core.js,icons.js,index.html,logo.png,style.css} "$res/Web/"
cp src/Chrome/{16.png,48.png,128.png,page.js,worker.js,manifest.json} "$res/Chrome/"
cp work/MacGuide.html "$res/guide.html"
cp work/MacGuide.html "$stage/使用说明.html"
if [[ ! -L "$stage/Applications" ]]; then ln -s /Applications "$stage/Applications"; fi
for arch in arm64 x86_64; do
 swiftc -O -target "$arch-apple-macos14.0" -module-cache-path src/build/mod src/Sources/{NativeHost,Transport}.swift -o work/RelayHost-$arch
 swiftc -O -target "$arch-apple-macos14.0" -module-cache-path src/build/mod src/Sources/{App,Library,Links,Transport}.swift -o work/Relay-$arch
done
for name in RelayHost Relay; do
 lipo -create work/$name-arm64 work/$name-x86_64 -output "$contents/MacOS/$name"
 lipo -archs "$contents/MacOS/$name"
done
plutil -lint "$contents/Info.plist"
codesign --force --sign - --timestamp=none "$contents/MacOS/RelayHost"
codesign --force --sign - --timestamp=none "$app"
codesign --verify --deep --strict --all-architectures "$app"

