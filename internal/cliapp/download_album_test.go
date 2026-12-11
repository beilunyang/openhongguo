package cliapp

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/beilunyang/openhongguo/sdk"
	"github.com/beilunyang/openhongguo/sdk/model"
)

// albumService serves one UGC album and resolves its videos to clear streams.
type albumService struct {
	seqService
	album    *model.Album
	albumIDs []string
	mu       sync.Mutex
	opts     []sdk.PlaybackOptions
}

func (s *albumService) GetAlbum(_ context.Context, id string, _ sdk.AlbumOptions) (*model.Album, error) {
	s.albumIDs = append(s.albumIDs, id)
	return s.album, nil
}

func (s *albumService) ResolvePlayback(_ context.Context, id string, opts sdk.PlaybackOptions) (*model.Playback, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resolved = append(s.resolved, id)
	s.opts = append(s.opts, opts)
	return &model.Playback{EpisodeID: id, Streams: []model.Stream{
		{Definition: "720p", URL: "https://media.invalid/" + id + ".mp4"},
	}}, nil
}

// fileMedia writes every saved stream to its path.
type fileMedia struct {
	fakeMedia
	mu    sync.Mutex
	saved []string
}

func (m *fileMedia) Save(_ context.Context, url, path string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.saved = append(m.saved, url)
	return 3, os.WriteFile(path, []byte("mp4"), 0o644)
}

func ugcAlbum() *model.Album {
	return &model.Album{ID: "7100000000000301", Title: "《合集》", UGC: true, Seasons: []model.Season{
		{SeriesID: "7100000000000311", Index: 1, EpisodeCount: 1},
		{SeriesID: "7100000000000312", Index: 2, EpisodeCount: 1},
		{SeriesID: "7100000000000313", Index: 3, EpisodeCount: 1},
	}}
}

func TestDownloadAlbumByID(t *testing.T) {
	svc := &albumService{album: ugcAlbum()}
	media := &fileMedia{}
	dir := t.TempDir()
	var out bytes.Buffer
	deps := Dependencies{Service: svc, Media: media, Stdout: &out, Stderr: io.Discard}
	if code := Run(context.Background(), []string{"download", "7100000000000301", "--album", "--episodes", "2-3", "--dir", dir}, deps); code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	if len(svc.albumIDs) != 1 || svc.albumIDs[0] != "7100000000000301" {
		t.Fatalf("album ids = %q", svc.albumIDs)
	}
	if len(svc.opts) != 2 || !svc.opts[0].AlbumVideo || !svc.opts[1].AlbumVideo {
		t.Fatalf("playback options = %+v", svc.opts)
	}
	for _, name := range []string{"第002集.mp4", "第003集.mp4"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "第001集.mp4")); err == nil {
		t.Fatal("episode outside the range was saved")
	}
	if !strings.Contains(out.String(), "2\t"+filepath.Join(dir, "第002集.mp4")+"\t3") {
		t.Fatalf("stdout = %q", out.String())
	}
}

func TestDownloadAlbumFromSearchTitle(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	svc := &albumService{album: ugcAlbum()}
	svc.results = []model.SeriesSummary{{ID: "7100000000000301", Title: "《合集》", EpisodeCount: 3, Category: model.CategoryAlbum}}
	var errOut bytes.Buffer
	deps := Dependencies{Service: svc, Media: &fileMedia{}, Stdout: io.Discard, Stderr: &errOut}
	if code := Run(context.Background(), []string{"download", "合集", "--episodes", "1"}, deps); code != ExitOK {
		t.Fatalf("exit %d (%s)", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join("《合集》", "第001集.mp4")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errOut.String(), "album, 7100000000000301") {
		t.Fatalf("stderr = %q", errOut.String())
	}
}

func TestPlaySkipsAlbumSearchResults(t *testing.T) {
	svc := &seqService{playService: playService{episodes: threeEpisodes()}, results: []model.SeriesSummary{
		{ID: "7100000000000301", Title: "全球死考", Category: model.CategoryAlbum},
		{ID: "7100000000000101", Title: "全球死考第一季", EpisodeCount: 3},
	}}
	deps := Dependencies{Service: svc, Media: &fakeMedia{}, Stdout: io.Discard, Stderr: io.Discard}
	if code := Run(context.Background(), []string{"play", "全球死考", "--url"}, deps); code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	if len(svc.resolved) != 1 || svc.resolved[0] != "7100000000000201" {
		t.Fatalf("resolved = %q", svc.resolved)
	}
}

func TestDownloadAlbumRejectsMultiSeasonAlbum(t *testing.T) {
	svc := &albumService{album: &model.Album{ID: "7100000000000501", Seasons: []model.Season{{SeriesID: "7100000000000101", Index: 1}}}}
	deps := Dependencies{Service: svc, Media: &fileMedia{}, Stdout: io.Discard, Stderr: io.Discard}
	for _, args := range [][]string{
		{"download", "7100000000000501", "--album", "--dir", t.TempDir()},
		{"download", "合集", "--album"},
		{"download", "7100000000000301", "--album=yes"},
	} {
		if code := Run(context.Background(), args, deps); code != ExitUsage {
			t.Fatalf("%v exit %d", args, code)
		}
	}
	if len(svc.resolved) != 0 {
		t.Fatalf("resolved = %q", svc.resolved)
	}
}
