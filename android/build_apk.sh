#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
BUILD_DIR="$SCRIPT_DIR/build"
OUT_APK="$ROOT_DIR/FuriaDeEsparta.apk"

SDK_ROOT="${ANDROID_HOME:-/opt/android-sdk}"
BT_DIR="$SDK_ROOT/build-tools/35.0.0"
ANDROID_JAR="$SDK_ROOT/platforms/android-35/android.jar"

AAPT2="$BT_DIR/aapt2"
D8="$BT_DIR/d8"
ZIPALIGN="$BT_DIR/zipalign"
APKSIGNER="$BT_DIR/apksigner"

KEYSTORE_DIR="/home/antigravity/.android"
KEYSTORE="$KEYSTORE_DIR/furia_de_esparta_release.keystore"
KEY_ALIAS="furia"
KEY_PASS="furiaesparta123"

rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR/assets" "$BUILD_DIR/gen" "$BUILD_DIR/classes" "$BUILD_DIR/dex"

# Copy single-file offline game HTML into APK assets
cp "$ROOT_DIR/furia_de_esparta.html" "$BUILD_DIR/assets/furia_de_esparta.html"

# Compile & link resources
"$AAPT2" compile --dir "$SCRIPT_DIR/res" -o "$BUILD_DIR/res.zip"
"$AAPT2" link \
  -o "$BUILD_DIR/unaligned.apk" \
  -I "$ANDROID_JAR" \
  --manifest "$SCRIPT_DIR/AndroidManifest.xml" \
  --java "$BUILD_DIR/gen" \
  -A "$BUILD_DIR/assets" \
  --min-sdk-version 24 \
  --target-sdk-version 35 \
  --version-code 130 \
  --version-name 1.3.0 \
  --auto-add-overlay \
  "$BUILD_DIR/res.zip"

# Compile Java sources (API 24+ compatible bytecode)
mapfile -t JAVA_FILES < <(find "$SCRIPT_DIR/src" "$BUILD_DIR/gen" -name '*.java')
javac -source 11 -target 11 -classpath "$ANDROID_JAR" -d "$BUILD_DIR/classes" "${JAVA_FILES[@]}"

# Dex bytecode with D8
mapfile -t CLASS_FILES < <(find "$BUILD_DIR/classes" -name '*.class')
"$D8" --min-api 24 --lib "$ANDROID_JAR" --output "$BUILD_DIR/dex" "${CLASS_FILES[@]}"

# Pack classes.dex into unaligned APK
python3 - "$BUILD_DIR/unaligned.apk" "$BUILD_DIR/dex/classes.dex" <<'PY'
import sys, zipfile
apk_path, dex_path = sys.argv[1], sys.argv[2]
with zipfile.ZipFile(apk_path, "a", compression=zipfile.ZIP_DEFLATED) as zf:
    zf.write(dex_path, arcname="classes.dex")
PY

# Align APK
"$ZIPALIGN" -f -p 4 "$BUILD_DIR/unaligned.apk" "$BUILD_DIR/aligned.apk"

# Generate persistent release keystore outside repo if missing
if [[ ! -f "$KEYSTORE" ]]; then
  mkdir -p "$KEYSTORE_DIR"
  keytool -genkeypair \
    -keystore "$KEYSTORE" \
    -alias "$KEY_ALIAS" \
    -keyalg RSA \
    -keysize 2048 \
    -validity 10000 \
    -storepass "$KEY_PASS" \
    -keypass "$KEY_PASS" \
    -dname "CN=Furia de Esparta, OU=Games, O=Sparta, L=Brazil, S=BR, C=BR"
fi

# Sign APK (v1 + v2 + v3)
"$APKSIGNER" sign \
  --v1-signing-enabled true \
  --v2-signing-enabled true \
  --v3-signing-enabled true \
  --ks "$KEYSTORE" \
  --ks-key-alias "$KEY_ALIAS" \
  --ks-pass "pass:$KEY_PASS" \
  --key-pass "pass:$KEY_PASS" \
  --out "$OUT_APK" \
  "$BUILD_DIR/aligned.apk"

echo "APK_BUILT: $OUT_APK ($(stat -c%s "$OUT_APK") bytes)"
"$APKSIGNER" verify --verbose "$OUT_APK"
"$AAPT2" dump badging "$OUT_APK" | head -n 20
