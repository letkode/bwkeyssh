package keys

import (
	"bytes"
	"crypto"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

type manifestEntry struct {
	File        string `json:"file"`
	Format      string `json:"format"`
	Algorithm   string `json:"algorithm"`
	Fingerprint string `json:"fingerprint"`
	Passphrase  string `json:"passphrase"`
}

type manifest struct {
	Passphrase string          `json:"passphrase"`
	Files      []manifestEntry `json:"files"`
}

var testdataDir = filepath.Join("..", "..", "testdata", "keys")

func loadManifest(t *testing.T) manifest {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testdataDir, "manifest.json"))
	if err != nil {
		t.Fatalf("read manifest (run make testdata): %v", err)
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testdataDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func isPrivate(f Format) bool {
	switch f {
	case OpenSSH, PEMPKCS1, PEMSEC1, PKCS8, PKCS8Encrypted, PPKv2, PPKv3:
		return true
	}
	return false
}

// passFunc returns a PassphraseFunc that counts its calls.
func passFunc(pass string, calls *int) PassphraseFunc {
	return func() ([]byte, error) {
		*calls++
		return []byte(pass), nil
	}
}

func fingerprintOf(t *testing.T, key crypto.Signer) string {
	t.Helper()
	pub, err := PublicKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return Fingerprint(pub)
}

func TestDetect(t *testing.T) {
	for _, e := range loadManifest(t).Files {
		t.Run(e.File, func(t *testing.T) {
			got, err := Detect(readFixture(t, e.File))
			if got != Format(e.Format) {
				t.Fatalf("Detect = %q, want %q (err %v)", got, e.Format, err)
			}
			if (got == Unknown) != errors.Is(err, ErrUnknownFormat) {
				t.Fatalf("err = %v for format %q", err, got)
			}
		})
	}
}

func TestParse(t *testing.T) {
	m := loadManifest(t)
	for _, e := range m.Files {
		if !isPrivate(Format(e.Format)) {
			continue
		}
		t.Run(e.File, func(t *testing.T) {
			var calls int
			key, _, err := Parse(readFixture(t, e.File), passFunc(e.Passphrase, &calls))
			if err != nil {
				t.Fatal(err)
			}
			if got := fingerprintOf(t, key); got != e.Fingerprint {
				t.Fatalf("fingerprint = %s, want %s", got, e.Fingerprint)
			}
			if wantCalls := map[bool]int{true: 1, false: 0}[e.Passphrase != ""]; calls != wantCalls {
				t.Fatalf("passphrase asked %d times, want %d", calls, wantCalls)
			}
		})
	}
}

func TestParsePassphraseErrors(t *testing.T) {
	m := loadManifest(t)
	for _, e := range m.Files {
		if !isPrivate(Format(e.Format)) || e.Passphrase == "" {
			continue
		}
		t.Run(e.File, func(t *testing.T) {
			data := readFixture(t, e.File)
			if _, _, err := Parse(data, nil); !errors.Is(err, ErrPassphraseRequired) {
				t.Fatalf("nil passphrase source: err = %v, want ErrPassphraseRequired", err)
			}
			var calls int
			if _, _, err := Parse(data, passFunc("wrong "+e.Passphrase, &calls)); !errors.Is(err, ErrWrongPassphrase) {
				t.Fatalf("wrong passphrase: err = %v, want ErrWrongPassphrase", err)
			}
			if _, _, err := Parse(data, passFunc("", &calls)); !errors.Is(err, ErrWrongPassphrase) {
				t.Fatalf("empty passphrase: err = %v, want ErrWrongPassphrase", err)
			}
		})
	}
}

func TestParseRejectsNonPrivateKeys(t *testing.T) {
	for _, e := range loadManifest(t).Files {
		if isPrivate(Format(e.Format)) {
			continue
		}
		t.Run(e.File, func(t *testing.T) {
			_, _, err := Parse(readFixture(t, e.File), nil)
			if !errors.Is(err, ErrNotPrivateKey) && !errors.Is(err, ErrUnknownFormat) {
				t.Fatalf("err = %v, want ErrNotPrivateKey or ErrUnknownFormat", err)
			}
		})
	}
}

func TestParseComment(t *testing.T) {
	tests := []struct{ file, pass, want string }{
		{"ed25519_openssh", "", "testkey-ed25519"},
		{"rsa2048_openssh", "", "testkey-rsa2048"},
		{"ecdsa256_openssh_crlf", "", "testkey-ecdsa256"},
		{"ed25519_openssh_enc", "test-passphrase", ""}, // not readable without decrypting
		{"ed25519_v3.ppk", "", "testkey-ed25519"},
		{"rsa2048_v2_enc.ppk", "test-passphrase", "testkey-rsa2048"},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			var calls int
			_, comment, err := Parse(readFixture(t, tt.file), passFunc(tt.pass, &calls))
			if err != nil || comment != tt.want {
				t.Fatalf("comment = %q, err = %v; want %q", comment, err, tt.want)
			}
		})
	}
}

// outputs lists what Marshal can write, with and without a passphrase.
var outputs = []struct {
	name       string
	format     Format
	opts       Options
	passphrase bool
}{
	{"openssh", OpenSSH, Options{}, false},
	{"openssh with passphrase", OpenSSH, Options{}, true},
	{"pem", PEM, Options{}, false},
	{"pkcs8", PKCS8, Options{}, false},
	{"pkcs8 with passphrase", PKCS8, Options{}, true},
	{"ppk v2", PPK, Options{PPKVersion: 2}, false},
	{"ppk v2 with passphrase", PPK, Options{PPKVersion: 2}, true},
	{"ppk v3", PPK, Options{PPKVersion: 3}, false},
	{"ppk v3 with passphrase", PPK, Options{PPKVersion: 3}, true},
}

var algorithms = []struct{ name, file string }{
	{"ed25519", "ed25519_openssh"},
	{"rsa", "rsa2048_openssh"},
	{"ecdsa", "ecdsa256_openssh"},
}

func TestMarshalRoundTrip(t *testing.T) {
	const pass = "round-trip passphrase"
	for _, alg := range algorithms {
		key, _, err := Parse(readFixture(t, alg.file), nil)
		if err != nil {
			t.Fatal(err)
		}
		want := fingerprintOf(t, key)
		for _, out := range outputs {
			t.Run(alg.name+"/"+out.name, func(t *testing.T) {
				opts := out.opts
				opts.Comment = "round-trip"
				if out.passphrase {
					opts.Passphrase = []byte(pass)
				}
				data, err := Marshal(key, out.format, opts)
				if err != nil {
					t.Fatal(err)
				}
				var calls int
				back, comment, err := Parse(data, passFunc(pass, &calls))
				if err != nil {
					t.Fatalf("Parse(Marshal) = %v\n%s", err, firstLine(data))
				}
				if got := fingerprintOf(t, back); got != want {
					t.Fatalf("fingerprint = %s, want %s", got, want)
				}
				if out.passphrase != (calls == 1) {
					t.Fatalf("passphrase asked %d times (encrypted output = %v)", calls, out.passphrase)
				}
				// Comments survive where the format stores them readably.
				if (out.format == PPK || (out.format == OpenSSH && !out.passphrase)) && comment != "round-trip" {
					t.Fatalf("comment = %q", comment)
				}
			})
		}
	}
}

func firstLine(b []byte) string {
	line, _, _ := bytes.Cut(b, []byte("\n"))
	return string(line)
}

func TestMarshalPEMFlavour(t *testing.T) {
	want := map[string]string{
		"ed25519": "-----BEGIN PRIVATE KEY-----",
		"rsa":     "-----BEGIN RSA PRIVATE KEY-----",
		"ecdsa":   "-----BEGIN EC PRIVATE KEY-----",
	}
	for _, alg := range algorithms {
		t.Run(alg.name, func(t *testing.T) {
			key, _, err := Parse(readFixture(t, alg.file), nil)
			if err != nil {
				t.Fatal(err)
			}
			data, err := Marshal(key, PEM, Options{})
			if err != nil {
				t.Fatal(err)
			}
			if got := firstLine(data); got != want[alg.name] {
				t.Fatalf("header = %q, want %q", got, want[alg.name])
			}
		})
	}
}

func TestMarshalErrors(t *testing.T) {
	rsaKey, _, err := Parse(readFixture(t, "rsa2048_openssh"), nil)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		format Format
		opts   Options
	}{
		{"legacy PEM refuses a passphrase", PEMPKCS1, Options{Passphrase: []byte("x")}},
		{"SEC1 needs an ECDSA key", PEMSEC1, Options{}},
		{"unsupported PPK version", PPK, Options{PPKVersion: 9}},
		{"encrypted PKCS#8 needs a passphrase", PKCS8Encrypted, Options{}},
		{"not an output format", Certificate, Options{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Marshal(rsaKey, tt.format, tt.opts); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestPPKTamperedMAC(t *testing.T) {
	data := readFixture(t, "ed25519_v3.ppk")
	tampered := bytes.Replace(data, []byte("Comment: testkey-ed25519"), []byte("Comment: testkey-ed25518"), 1)
	if bytes.Equal(data, tampered) {
		t.Fatal("fixture did not change")
	}
	if _, _, err := Parse(tampered, nil); err == nil {
		t.Fatal("a PPK whose content no longer matches its MAC must be rejected")
	}
}

func TestPublicHelpers(t *testing.T) {
	key, _, err := Parse(readFixture(t, "ed25519_openssh"), nil)
	if err != nil {
		t.Fatal(err)
	}
	pub, err := PublicKey(key)
	if err != nil {
		t.Fatal(err)
	}
	wantPub := strings.TrimSpace(string(readFixture(t, "ed25519.pub")))
	if got := AuthorizedKey(pub, "testkey-ed25519"); got != wantPub {
		t.Fatalf("AuthorizedKey = %q, want %q", got, wantPub)
	}
	if got := AuthorizedKey(pub, ""); strings.Contains(got, "testkey") || strings.HasSuffix(got, " ") {
		t.Fatalf("AuthorizedKey without comment = %q", got)
	}
	if Algorithm(pub) != "ed25519" {
		t.Fatalf("Algorithm = %q", Algorithm(pub))
	}
	if _, _, _, _, err := ssh.ParseAuthorizedKey([]byte(AuthorizedKey(pub, "c"))); err != nil {
		t.Fatal(err)
	}
}

// TestExternalTools checks that what Marshal writes is readable by the real
// ssh-keygen and puttygen and gives the same public key. It skips when the
// tools are missing.
func TestExternalTools(t *testing.T) {
	const pass = "external passphrase"
	sshKeygen, sshErr := exec.LookPath("ssh-keygen")
	puttygen, puttyErr := exec.LookPath("puttygen")
	if sshErr != nil && puttyErr != nil {
		t.Skip("neither ssh-keygen nor puttygen is installed")
	}
	dir := t.TempDir()
	passFile := filepath.Join(dir, "pass")
	if err := os.WriteFile(passFile, []byte(pass), 0o600); err != nil {
		t.Fatal(err)
	}
	// Older ssh-keygen builds (macOS, Windows) cannot read Ed25519 in PKCS#8,
	// not even the file openssl wrote. Probe with the fixture before blaming
	// the output of Marshal.
	ed25519PKCS8Readable := false
	if sshErr == nil {
		probe := filepath.Join(dir, "probe")
		if err := os.WriteFile(probe, readFixture(t, "ed25519_pkcs8.pem"), 0o600); err != nil {
			t.Fatal(err)
		}
		ed25519PKCS8Readable = exec.Command(sshKeygen, "-y", "-f", probe).Run() == nil
	}
	for _, alg := range algorithms {
		key, _, err := Parse(readFixture(t, alg.file), nil)
		if err != nil {
			t.Fatal(err)
		}
		pub, _ := PublicKey(key)
		wantFields := strings.Fields(AuthorizedKey(pub, ""))

		for _, out := range outputs {
			isPPK := out.format == PPK
			if (isPPK && puttyErr != nil) || (!isPPK && sshErr != nil) {
				continue
			}
			if out.format == PKCS8 && out.passphrase {
				continue // ssh-keygen cannot read PBES2 PKCS#8 with -P on every build
			}
			if alg.name == "ed25519" && (out.format == PEM || out.format == PKCS8) && !ed25519PKCS8Readable {
				continue // this ssh-keygen cannot read Ed25519 PKCS#8 at all
			}
			t.Run(alg.name+"/"+out.name, func(t *testing.T) {
				opts := out.opts
				if out.passphrase {
					opts.Passphrase = []byte(pass)
				}
				data, err := Marshal(key, out.format, opts)
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(t.TempDir(), "key")
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatal(err)
				}
				var cmd *exec.Cmd
				switch {
				case isPPK && out.passphrase:
					cmd = exec.Command(puttygen, path, "-O", "public-openssh", "--old-passphrase", passFile)
				case isPPK:
					cmd = exec.Command(puttygen, path, "-O", "public-openssh")
				case out.passphrase:
					cmd = exec.Command(sshKeygen, "-y", "-P", pass, "-f", path)
				default:
					cmd = exec.Command(sshKeygen, "-y", "-f", path)
				}
				got, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%v: %v\n%s", cmd.Args[0], err, got)
				}
				gotFields := strings.Fields(string(got))
				if len(gotFields) < 2 || gotFields[0] != wantFields[0] || gotFields[1] != wantFields[1] {
					t.Fatalf("external tool read a different key:\n got %q\nwant %q", got, wantFields)
				}
			})
		}
	}
}

func TestOpenSSHPublicKeyNeedsNoPassphrase(t *testing.T) {
	for _, e := range loadManifest(t).Files {
		if Format(e.Format) != OpenSSH {
			continue
		}
		t.Run(e.File, func(t *testing.T) {
			pub, err := OpenSSHPublicKey(readFixture(t, e.File))
			if err != nil {
				t.Fatal(err)
			}
			if got := Fingerprint(pub); got != e.Fingerprint {
				t.Fatalf("fingerprint = %s, want %s", got, e.Fingerprint)
			}
		})
	}
	if _, err := OpenSSHPublicKey([]byte("not a key")); err == nil {
		t.Fatal("garbage must fail")
	}
}

// TestMarshalOpenSSHLineWidth pins the 70 columns of ssh-keygen: the
// Bitwarden desktop agent did not load keys wrapped at 64.
func TestMarshalOpenSSHLineWidth(t *testing.T) {
	for _, alg := range algorithms {
		key, _, err := Parse(readFixture(t, alg.file), nil)
		if err != nil {
			t.Fatal(err)
		}
		for name, pass := range map[string][]byte{"plain": nil, "encrypted": []byte("secret")} {
			t.Run(alg.name+"/"+name, func(t *testing.T) {
				data, err := Marshal(key, OpenSSH, Options{Comment: "width", Passphrase: pass})
				if err != nil {
					t.Fatal(err)
				}
				lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
				if lines[0] != "-----BEGIN OPENSSH PRIVATE KEY-----" || lines[len(lines)-1] != "-----END OPENSSH PRIVATE KEY-----" {
					t.Fatalf("armour = %q ... %q", lines[0], lines[len(lines)-1])
				}
				body := lines[1 : len(lines)-1]
				for i, l := range body {
					if last := i == len(body)-1; (!last && len(l) != 70) || len(l) > 70 || l == "" {
						t.Fatalf("line %d of %d has %d columns", i+1, len(body), len(l))
					}
				}
			})
		}
	}
}
