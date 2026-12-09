#!/usr/bin/env bash
# Regenerates testdata/keys: throw-away test keys in every format the key
# package must understand, plus files that are NOT private keys, and a
# manifest.json with the expected format and fingerprint of each file.
# Needs ssh-keygen, puttygen and openssl (development only).
set -euo pipefail

for tool in ssh-keygen puttygen openssl; do
  command -v "$tool" >/dev/null || { echo "missing tool: $tool" >&2; exit 1; }
done

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
out="$root/testdata/keys"
PASS="test-passphrase"

rm -rf "$out"
mkdir -p "$out"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
printf '%s' "$PASS" >"$work/pass"

manifest="$work/manifest.tsv"
: >"$manifest"
# record <file> <format> <algorithm> <fingerprint> <passphrase>
record() { printf '%s\t%s\t%s\t%s\t%s\n' "$@" >>"$manifest"; }

crlf() { sed 's/$/\r/' "$1" >"$2"; }
bom() { { printf '\xef\xbb\xbf'; cat "$1"; } >"$2"; }
fingerprint() { ssh-keygen -l -E sha256 -f "$1" | awk '{print $2}'; }

# Plain OpenSSH private key per algorithm, in $work/<id>.
gen_openssh() {
  local id="$1" alg="$2"
  case "$alg" in
    ed25519)
      # Generated with openssl and converted, so the same key exists as PKCS#8.
      openssl genpkey -algorithm ed25519 -out "$work/$id.pkcs8"
      cp "$work/$id.pkcs8" "$work/$id"
      chmod 600 "$work/$id"
      ssh-keygen -q -p -N "" -f "$work/$id" >/dev/null
      ssh-keygen -q -c -C "testkey-$id" -f "$work/$id" >/dev/null
      ;;
    rsa)
      ssh-keygen -q -t rsa -b 2048 -N "" -C "testkey-$id" -f "$work/$id"
      ;;
    ecdsa)
      ssh-keygen -q -t ecdsa -b 256 -N "" -C "testkey-$id" -f "$work/$id"
      ;;
  esac
  ssh-keygen -y -f "$work/$id" | sed "s/\$/ testkey-$id/" >"$work/$id.pub"
}

emit_key() {
  local id="$1" alg="$2"
  local src="$work/$id" fp
  fp="$(fingerprint "$work/$id.pub")"

  # Public keys: OpenSSH one-liner and RFC 4716 ("SSH2").
  cp "$work/$id.pub" "$out/$id.pub"
  record "$id.pub" public-openssh "$alg" "$fp" ""
  ssh-keygen -e -m RFC4716 -f "$work/$id.pub" >"$out/${id}_rfc4716.pub"
  record "${id}_rfc4716.pub" public-ssh2 "$alg" "$fp" ""

  # OpenSSH private key, without and with passphrase.
  cp "$src" "$out/${id}_openssh"
  record "${id}_openssh" openssh "$alg" "$fp" ""
  cp "$src" "$work/$id.enc" && chmod 600 "$work/$id.enc"
  ssh-keygen -q -p -P "" -N "$PASS" -f "$work/$id.enc" >/dev/null
  cp "$work/$id.enc" "$out/${id}_openssh_enc"
  record "${id}_openssh_enc" openssh "$alg" "$fp" "$PASS"

  # Legacy PEM: PKCS#1 for RSA, SEC1 for ECDSA (Ed25519 has none).
  case "$alg" in
    rsa)
      cp "$src" "$work/$id.pem" && chmod 600 "$work/$id.pem"
      ssh-keygen -q -p -m PEM -N "" -f "$work/$id.pem" >/dev/null
      cp "$work/$id.pem" "$out/${id}_pkcs1.pem"
      record "${id}_pkcs1.pem" pem-pkcs1 "$alg" "$fp" ""
      crlf "$work/$id.pem" "$out/${id}_pkcs1_crlf.pem"
      record "${id}_pkcs1_crlf.pem" pem-pkcs1 "$alg" "$fp" ""
      ;;
    ecdsa)
      cp "$src" "$work/$id.pem" && chmod 600 "$work/$id.pem"
      ssh-keygen -q -p -m PEM -N "" -f "$work/$id.pem" >/dev/null
      cp "$work/$id.pem" "$out/${id}_sec1.pem"
      record "${id}_sec1.pem" pem-sec1 "$alg" "$fp" ""
      crlf "$work/$id.pem" "$out/${id}_sec1_crlf.pem"
      record "${id}_sec1_crlf.pem" pem-sec1 "$alg" "$fp" ""
      ;;
  esac

  # PKCS#8, plain and encrypted (PBES2, PBKDF2-HMAC-SHA256, AES-256-CBC).
  if [ "$alg" = ed25519 ]; then
    cp "$work/$id.pkcs8" "$work/$id.p8"
  else
    cp "$src" "$work/$id.p8" && chmod 600 "$work/$id.p8"
    ssh-keygen -q -p -m PKCS8 -N "" -f "$work/$id.p8" >/dev/null
  fi
  cp "$work/$id.p8" "$out/${id}_pkcs8.pem"
  record "${id}_pkcs8.pem" pkcs8 "$alg" "$fp" ""
  openssl pkcs8 -topk8 -v2 aes-256-cbc -passout "pass:$PASS" -in "$work/$id.p8" -out "$out/${id}_pkcs8_enc.pem"
  record "${id}_pkcs8_enc.pem" pkcs8-encrypted "$alg" "$fp" "$PASS"

  # PuTTY: PPK v2 and v3, without and with passphrase.
  for v in 2 3; do
    puttygen "$src" -O private -o "$out/${id}_v$v.ppk" --ppk-param "version=$v"
    record "${id}_v$v.ppk" "ppk-v$v" "$alg" "$fp" ""
    puttygen "$src" -O private -o "$out/${id}_v${v}_enc.ppk" --ppk-param "version=$v" --new-passphrase "$work/pass"
    record "${id}_v${v}_enc.ppk" "ppk-v$v" "$alg" "$fp" "$PASS"
  done

  # Line endings and BOM, as files edited on Windows arrive.
  crlf "$src" "$out/${id}_openssh_crlf"
  record "${id}_openssh_crlf" openssh "$alg" "$fp" ""
  bom "$src" "$out/${id}_openssh_bom"
  record "${id}_openssh_bom" openssh "$alg" "$fp" ""
  crlf "$out/${id}_v3.ppk" "$out/${id}_v3_crlf.ppk"
  record "${id}_v3_crlf.ppk" ppk-v3 "$alg" "$fp" ""
  bom "$work/$id.p8" "$out/${id}_pkcs8_bom.pem"
  record "${id}_pkcs8_bom.pem" pkcs8 "$alg" "$fp" ""
}

gen_openssh ed25519 ed25519; emit_key ed25519 ed25519
gen_openssh rsa2048 rsa;     emit_key rsa2048 rsa
gen_openssh ecdsa256 ecdsa;  emit_key ecdsa256 ecdsa

# Files that are not private keys: they must be reported, never imported.
openssl req -x509 -newkey rsa:2048 -nodes -days 3650 -subj "/CN=testdata.example" \
  -keyout "$work/cert.key" -out "$out/cert.crt" 2>/dev/null
record cert.crt certificate "" "" ""
cp "$out/cert.crt" "$out/cert.pem"
record cert.pem certificate "" "" ""
openssl req -new -key "$work/cert.key" -subj "/CN=testdata.example" -out "$out/request.csr"
record request.csr unknown "" "" ""
printf 'this is not a key\n' >"$out/notes.txt"
record notes.txt unknown "" "" ""
: >"$out/empty"
record empty unknown "" "" ""

# manifest.json from the TSV, with plain printf (no jq needed).
{
  printf '{\n  "passphrase": "%s",\n  "files": [\n' "$PASS"
  first=1
  while IFS=$'\t' read -r file format alg fp pass; do
    [ $first -eq 1 ] || printf ',\n'
    first=0
    printf '    {"file": "%s", "format": "%s", "algorithm": "%s", "fingerprint": "%s", "passphrase": "%s"}' \
      "$file" "$format" "$alg" "$fp" "$pass"
  done <"$manifest"
  printf '\n  ]\n}\n'
} >"$out/manifest.json"

echo "generated $(wc -l <"$manifest") files in $out"
