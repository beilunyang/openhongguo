package protocol

import (
	"bytes"
	"compress/gzip"
	"io"
	"strings"
	"testing"

	"github.com/beilunyang/openhongguo/sdk/model"
)

func TestParseSearchReadsAlbumCards(t *testing.T) {
	page, err := ParseSearch(fixture(t, "search-album.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 {
		t.Fatalf("items = %+v", page.Items)
	}
	album := page.Items[0]
	if album.ID != "7100000000000301" || album.Title != "《Fixture Wasteland》" || album.EpisodeCount != 3 || album.Category != model.CategoryAlbum || album.CoverURL == "" {
		t.Fatalf("album card = %+v", album)
	}
	if series := page.Items[1]; series.ID != "7100000000000101" || series.Category != "" {
		t.Fatalf("series card = %+v", series)
	}
}

func TestParseAlbumReadsUGCVideoList(t *testing.T) {
	album, err := ParseAlbum(fixture(t, "album-ugc.json"), "7100000000000301")
	if err != nil {
		t.Fatal(err)
	}
	if !album.UGC || album.ID != "7100000000000301" || album.Title != "《Fixture Wasteland》" || album.Owner != "Fixture Uploader" {
		t.Fatalf("album = %+v", album)
	}
	if album.EpisodeCount != 3 || album.HotText != "918万热度" || album.CoverURL == "" || album.CoverExpiresAt.IsZero() || len(album.Subtitles) != 1 {
		t.Fatalf("album = %+v", album)
	}
	if len(album.Seasons) != 3 || album.SeasonCount != 3 {
		t.Fatalf("seasons = %+v", album.Seasons)
	}
	for i, s := range album.Seasons {
		if s.Index != i+1 || s.EpisodeCount != 1 || s.DurationSeconds == 0 {
			t.Fatalf("season %d = %+v", i, s)
		}
	}
	if album.Seasons[1].SeriesID != "7100000000000312" || album.Seasons[1].DurationSeconds != 117 {
		t.Fatalf("second = %+v", album.Seasons[1])
	}
}

func TestParseAlbumKeepsMultiSeasonShape(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"album_data":{"album_id_str":"7100000000000501","album_title":"Fixture Court","season_cnt":2,"series_list":[{"series_id_str":"7100000000000101","season_index":1,"episode_cnt":2},{"series_id_str":"7100000000000102","season_index":2}],"video_detail_list":[{"series_id_str":"7100000000000999"}]}}}`)
	album, err := ParseAlbum(raw, "7100000000000501")
	if err != nil {
		t.Fatal(err)
	}
	if album.UGC || album.Title != "Fixture Court" || len(album.Seasons) != 2 || album.Seasons[1].SeriesID != "7100000000000102" || album.Seasons[0].DurationSeconds != 0 {
		t.Fatalf("album = %+v", album)
	}
}

func TestParsePlaybackReadsNormalGearAsClear(t *testing.T) {
	raw := string(fixture(t, "album-video-playback.json"))
	pb, err := ParsePlayback([]byte(raw), "7100000000000311")
	if err != nil {
		t.Fatal(err)
	}
	if pb.Protected || len(pb.Streams) != 1 || pb.Streams[0].Protected || pb.Streams[0].URL != "https://media.invalid/album-720.mp4" {
		t.Fatalf("playback = %+v", pb)
	}
	gear := `\"gear_des_key\"`
	for _, c := range []struct{ name, old, new string }{
		{"encrypt gear", "1:normal", "1:encrypt"},
		{"encrypt_info", gear, `\"encrypt_info\":{\"encrypt\":true},` + gear},
		{"spade_a", gear, `\"spade_a\":\"fixture-spade\",` + gear},
	} {
		marked := strings.Replace(raw, c.old, c.new, 1)
		if marked == raw {
			t.Fatalf("%s: fixture has no %s", c.name, c.old)
		}
		if pb, err := ParsePlayback([]byte(marked), "7100000000000311"); err != nil || !pb.Protected {
			t.Fatalf("%s: protected = %v err = %v", c.name, pb != nil && pb.Protected, err)
		}
	}
}

func TestPlaybackV5BodyForUsesVideoTypeKey(t *testing.T) {
	for videoType, want := range map[string]string{
		PlaybackVideoTypeSeries: `"mixed_video_id_map":{"1004":["7100000000000201"]}`,
		PlaybackVideoTypePUGC:   `"mixed_video_id_map":{"1001":["7100000000000201"]}`,
	} {
		body, err := PlaybackV5BodyFor("7100000000000201", videoType)
		if err != nil {
			t.Fatal(err)
		}
		zr, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		plain, err := io.ReadAll(zr)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(plain), want) {
			t.Fatalf("%s body = %s", videoType, plain)
		}
	}
}
