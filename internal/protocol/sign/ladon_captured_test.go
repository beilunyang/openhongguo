package sign

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestCapturedLadonMatchesAppTraffic re-encrypts every x-ladon in the real TikTok
// 48.1.4 capture (163 signed requests) with the captured nonce (first 4 bytes of
// the header), the x-khronos second and the aid from the query. All must match
// byte-for-byte.
func TestCapturedLadonMatchesAppTraffic(t *testing.T) {
	raw, err := os.ReadFile("/Users/legoless/Projects/blubblub/social-apps/local/rea/rebuild/receipts/captured_48_1_4_signed_requests_v2.json")
	if err != nil {
		t.Fatal(err)
	}
	var d struct {
		Requests []struct {
			Path    string            `json:"path"`
			Headers map[string]string `json:"headers"`
		} `json:"requests"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	reAid := regexp.MustCompile(`[?&]aid=(\d+)`)
	ok, bad := 0, 0
	for _, r := range d.Requests {
		ladon, okH := r.Headers["x-ladon"]
		if !okH || ladon == "" {
			continue
		}
		b, _ := base64.StdEncoding.DecodeString(ladon)
		nonce := binary.LittleEndian.Uint32(b[:4])
		ts, _ := strconv.ParseUint(r.Headers["x-khronos"], 10, 64)
		q := r.Path
		if i := strings.IndexByte(q, '?'); i >= 0 {
			q = q[i+1:]
		}
		got := ladonHeaderForRequest(q, uint32(ts), nonce)
		if got == ladon {
			ok++
		} else {
			bad++
			if bad <= 3 {
				m := reAid.FindStringSubmatch(r.Path)
				fmt.Println("MISS", r.Path[:70], m)
			}
		}
	}
	fmt.Printf("LADON_CAPTURED ok=%d bad=%d total=%d\n", ok, bad, ok+bad)
	if ok != 163 || bad != 0 {
		t.Fatalf("ladon capture parity: ok=%d bad=%d", ok, bad)
	}
}

// TestLadonProfiles pins the three Ladon profiles the app uses.
func TestLadonProfiles(t *testing.T) {
	const ts, nonce = 1798545625, uint32(0x9abcdef1)
	// Player (aid 8662): 1611921764 license, key aid == plaintext aid.
	player := "device_id=2688731965041840&iid=2688731965045936&aid=8662&version_name=7.4.3.32&_rticket=1798545625137"
	if got, want := ladonHeaderForRequest(player, ts, nonce), ladonHeader(ts, nonce, "8662"); got != want {
		t.Fatalf("player ladon changed: %s", got)
	}
	if want := "8d68mtyGXTHcXWt1eQHXHRdLLPCuGRRst2xKgvp2vFPI4uUJ"; ladonHeaderForRequest(player, ts, nonce) != want {
		t.Fatalf("player ladon = %s", ladonHeaderForRequest(player, ts, nonce))
	}
	// App (aid 1233): 2142840551 license.
	app := "device_id=1&aid=1233&version_code=480104"
	if got := ladonHeaderForRequest(app, ts, nonce); got != ladonHeaderWithAid(ts, nonce, "1233", "1233", "2142840551") {
		t.Fatalf("app ladon = %s", got)
	}
	// /common/?aid=331163: key by 331163, plaintext keeps 1233.
	common := "aid=331163&new_cluster=1&device_platform=android"
	if got := ladonHeaderForRequest(common, ts, nonce); got != ladonHeaderWithAid(ts, nonce, "331163", "1233", "2142840551") {
		t.Fatalf("common ladon = %s", got)
	}
}
