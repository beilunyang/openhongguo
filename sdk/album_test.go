package sdk_test

import (
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/beilunyang/openhongguo/internal/protocol"
	"github.com/beilunyang/openhongguo/sdk"
)

func TestAlbumVideoPlaybackUsesPUGCKey(t *testing.T) {
	reg := fixture(t, "register-response.json")
	model := fixture(t, "album-video-playback.json")
	var body string
	client, _ := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case protocol.PathRegister:
			_, _ = w.Write(reg)
		case protocol.PathPlaybackV5:
			zr, err := gzip.NewReader(r.Body)
			if err != nil {
				t.Errorf("playback body is not gzip: %v", err)
				return
			}
			plain, _ := io.ReadAll(zr)
			body = string(plain)
			_, _ = w.Write(model)
		default:
			http.NotFound(w, r)
		}
	}))
	pb, err := client.ResolvePlayback(context.Background(), "7100000000000311", sdk.PlaybackOptions{AlbumVideo: true})
	if err != nil {
		t.Fatal(err)
	}
	if pb.Protected || len(pb.Streams) != 1 || pb.Streams[0].URL != "https://media.invalid/album-720.mp4" {
		t.Fatalf("playback = %+v", pb)
	}
	if !strings.Contains(body, `"mixed_video_id_map":{"1001":["7100000000000311"]}`) {
		t.Fatalf("playback body = %s", body)
	}
}
