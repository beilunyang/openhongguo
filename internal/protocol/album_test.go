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

func TestParsePUGCPlaybackIgnoresFormatDescriptor(t *testing.T) {
	raw := fixture(t, "album-video-playback.json")
	// The plain parser reads gear_des_key and check_info as protection.
	if pb, err := ParsePlayback(raw, "7100000000000311"); err != nil || !pb.Protected {
		t.Fatalf("series parser: protected = %v err = %v", pb != nil && pb.Protected, err)
	}
	pb, err := ParsePUGCPlayback(raw, "7100000000000311")
	if err != nil {
		t.Fatal(err)
	}
	if pb.Protected || len(pb.Streams) != 1 || pb.Streams[0].Protected || pb.Streams[0].URL != "https://media.invalid/album-720.mp4" {
		t.Fatalf("playback = %+v", pb)
	}
	// encrypt_info still marks an album video as protected.
	marked := strings.Replace(string(raw), `\"gear_des_key\"`, `\"encrypt_info\":{\"encrypt\":true},\"gear_des_key\"`, 1)
	if pb, err := ParsePUGCPlayback([]byte(marked), "7100000000000311"); err != nil || !pb.Protected {
		t.Fatalf("encrypted album video: protected = %v err = %v", pb != nil && pb.Protected, err)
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
