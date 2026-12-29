package sign

import (
	"encoding/base64"
	"strings"
	"testing"
)

// TestPlaybackV5SignerRealEnvelopes checks that the V5 playback signer emits
// real Argus 551 and Ladon envelopes (not the 4-byte timestamp stubs SignGET
// and SignPOST still send) and that the fixed-nonce output is deterministic.
func TestPlaybackV5SignerRealEnvelopes(t *testing.T) {
	ts := int64(1_798_545_625_123)
	ent := &Entropy{ArgusNonce: 0x12345678, LadonNonce: 0x9abcdef1}
	pairs := [][2]string{{"device_id", "2688731965041840"}, {"iid", "2688731965045936"}, {"aid", "8662"}, {"version_name", "7.4.3.32"}, {"_rticket", ""}}
	query, headers, err := NewPlaybackV5Signer(ts).Sign(pairs, ts, []byte("gzip bytes"), ent)
	if err != nil {
		t.Fatal(err)
	}
	if query != "device_id=2688731965041840&iid=2688731965045936&aid=8662&version_name=7.4.3.32&_rticket=1798545625137" {
		t.Fatalf("query = %s", query)
	}
	argus := headers["x-argus"]
	ladon := headers["x-ladon"]
	if len(argus) < 200 || !strings.HasPrefix(argus, "8oHAH26S") {
		t.Fatalf("x-argus not a 551 envelope: len=%d prefix=%q", len(argus), argus[:min(12, len(argus))])
	}
	if len(ladon) != 48 {
		t.Fatalf("x-ladon len=%d want 48 (34-round ARX envelope)", len(ladon))
	}
	// Not the 4-byte khronos stubs: base64(le32(ts)) is 8 chars.
	if argus == base64.StdEncoding.EncodeToString(le32(uint32(ts/1000))) || ladon == base64.StdEncoding.EncodeToString(le32(uint32(ts/1000))) {
		t.Fatalf("placeholder envelope: argus=%s ladon=%s", argus, ladon)
	}
	// Fixed nonces are deterministic; fresh nonces vary.
	_, again, _ := NewPlaybackV5Signer(ts).Sign(pairs, ts, []byte("gzip bytes"), ent)
	if again["x-argus"] != argus || again["x-ladon"] != ladon {
		t.Fatalf("fixed-nonce signing is not deterministic")
	}
	_, fresh, _ := NewPlaybackV5Signer(ts).Sign(pairs, ts, []byte("gzip bytes"), nil)
	if fresh["x-argus"] == argus || fresh["x-ladon"] == ladon {
		t.Fatalf("fresh nonces produced identical envelopes")
	}
}

// TestSignPlaybackPOSTFixedNonce checks the legacy playback signer honours the
// same nonce fields, so both paths can be compared against fixed vectors.
func TestSignPlaybackPOSTFixedNonce(t *testing.T) {
	ent := &Entropy{ArgusNonce: 0x01020304, LadonNonce: 0x05060708}
	pairs := [][2]string{{"device_id", "7000000000000000001"}, {"aid", "1967"}}
	_, h1 := SignPlaybackPOST("/novel/player/video_model/v1/", pairs, 1_700_000_000_123, "7000000000000000001", "7.3.9.32", []byte("body"), ent)
	_, h2 := SignPlaybackPOST("/novel/player/video_model/v1/", pairs, 1_700_000_000_123, "7000000000000000001", "7.3.9.32", []byte("body"), ent)
	if h1["x-argus"] != h2["x-argus"] || h1["x-ladon"] != h2["x-ladon"] {
		t.Fatalf("fixed-nonce SignPlaybackPOST not deterministic")
	}
	if len(h1["x-argus"]) < 200 || len(h1["x-ladon"]) != 48 {
		t.Fatalf("unexpected envelope sizes: argus=%d ladon=%d", len(h1["x-argus"]), len(h1["x-ladon"]))
	}
}
