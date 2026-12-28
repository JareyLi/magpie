// Command signrelease writes a release's SHA256SUMS.sig: the ed25519
// signature, base64, over "magpie release <version>\n" and the SHA256SUMS
// text — the message internal/update's Release.verify checks.
//
// The fork's key is the UPDATE_SIGNING_KEY secret (base64 of its 32-byte
// seed); its public half is signingKey in internal/update/signed.go.
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: signrelease <version> <SHA256SUMS>")
		os.Exit(2)
	}
	version, sumsPath := os.Args[1], os.Args[2]
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("UPDATE_SIGNING_KEY")))
	if err != nil || len(seed) != ed25519.SeedSize {
		fmt.Fprintln(os.Stderr, "UPDATE_SIGNING_KEY is not the base64 of an ed25519 seed")
		os.Exit(1)
	}
	sums, err := os.ReadFile(sumsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	msg := "magpie release " + version + "\n" + string(sums)
	sig := ed25519.Sign(ed25519.NewKeyFromSeed(seed), []byte(msg))
	fmt.Println(base64.StdEncoding.EncodeToString(sig))
}
