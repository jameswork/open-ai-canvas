package protocol

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const toapisMagiPackage = "toapis-magi-video.yingce-plugin"
const toapisMagiProvider = "toapis-magi-video"

func toapisMagiAdapter(t *testing.T) Adapter {
	t.Helper()
	return officialPackageAdapter(t, toapisMagiPackage, toapisMagiProvider)
}

func toapisMagiOptions(values map[string]any) map[string]map[string]any {
	return map[string]map[string]any{toapisMagiProvider: values}
}

func toapisMagiAllowedFields() map[string]bool {
	return map[string]bool{
		"model": true, "video_generation_mode": true, "prompt": true, "duration": true,
		"aspect_ratio": true, "resolution": true, "generate_audio": true, "seed": true,
		"image_urls": true, "last_frame_url": true, "video_urls": true, "audio_urls": true,
		"client_business_id": true, "webhook": true,
	}
}

func assertToapisMagiFlatWhitelist(t *testing.T, body map[string]any) {
	t.Helper()
	allowed := toapisMagiAllowedFields()
	for key, value := range body {
		if !allowed[key] {
			t.Fatalf("forbidden field %q in MAGI-2 body: %#v", key, body)
		}
		switch typed := value.(type) {
		case []any:
			if len(typed) == 0 {
				t.Fatalf("empty array field %q must be omitted: %#v", key, body)
			}
		case nil:
			t.Fatalf("null field %q must be omitted: %#v", key, body)
		}
	}
}

func TestOfficialToapisMagiPackageIdentity(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "plugin-packages", toapisMagiPackage))
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := ParsePluginPackage(data)
	if err != nil {
		t.Fatal(err)
	}
	provider := pkg.Manifest.Contributes.Providers[0]
	if provider.ID != toapisMagiProvider || provider.BaseURL != "https://api.toapis.cn" || provider.Auth.Type != "bearer" || provider.Auth.Field != "apiKey" {
		t.Fatalf("provider = %#v", provider)
	}
	if !provider.RequiresPublicMediaURLs {
		t.Fatal("MAGI-2 / 2.5 must require public media URLs")
	}
	if len(provider.VideoOutputs) != 0 || len(provider.VideoModes) != 2 {
		t.Fatalf("videoOutputs = %#v, videoModes = %#v", provider.VideoOutputs, provider.VideoModes)
	}
	for _, model := range []string{"magi-2", "magi-2.5"} {
		if len(provider.VideoModes[model]) != 4 {
			t.Fatalf("videoModes[%s] = %#v", model, provider.VideoModes[model])
		}
	}
	adapter := toapisMagiAdapter(t)
	if adapter.Metadata().ID != toapisMagiProvider {
		t.Fatalf("adapter metadata = %#v", adapter.Metadata())
	}
}

func TestOfficialToapisMagiBuildsTextToVideo(t *testing.T) {
	adapter := toapisMagiAdapter(t)
	for _, model := range []string{"magi-2", "magi-2.5"} {
		t.Run(model, func(t *testing.T) {
			create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
				Model:       model,
				Prompt:      "A small boat crosses a quiet lake at sunrise, with gentle water sounds and distant birds.",
				Resolution:  "480p",
				Duration:    2,
				AspectRatio: "9:16",
				ProviderOptions: toapisMagiOptions(map[string]any{
					"generate_audio":     false,
					"seed":               0,
					"client_business_id": "order-42",
					"webhook":            "https://example.com/callback",
				}),
			}})
			if err != nil {
				t.Fatal(err)
			}
			if create.Method != "POST" || create.Path != "/v1/videos/generations" {
				t.Fatalf("create = %#v", create)
			}
			body := manifestTestBody(t, create)
			assertToapisMagiFlatWhitelist(t, body)
			for key, want := range map[string]any{
				"model": model, "video_generation_mode": "text_to_video", "resolution": "1080p",
				"duration": float64(4), "aspect_ratio": "9:16", "generate_audio": false,
				"seed": float64(0), "client_business_id": "order-42", "webhook": "https://example.com/callback",
			} {
				if body[key] != want {
					t.Fatalf("body[%s] = %#v, want %#v", key, body[key], want)
				}
			}
			for _, key := range []string{"image_urls", "last_frame_url", "video_urls", "audio_urls"} {
				if _, exists := body[key]; exists {
					t.Fatalf("text_to_video must omit %s: %#v", key, body)
				}
			}
		})
	}
}

func TestOfficialToapisMagiBuildsFirstFrameVideo(t *testing.T) {
	adapter := toapisMagiAdapter(t)
	images := []MediaReference{
		{URL: "https://cdn.example/end.png", Role: "last_frame", Order: 2},
		{URL: "https://cdn.example/start.png", Role: "first_frame", Order: 1},
	}
	for _, test := range []struct {
		model     string
		wantRatio string
	}{
		{"magi-2", "21:9"},
		{"magi-2.5", "16:9"},
	} {
		t.Run(test.model, func(t *testing.T) {
			create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: GenerationRequest{
				Model:       test.model,
				Prompt:      "The camera slowly pushes toward the subject and transitions smoothly into the ending composition.",
				Images:      images,
				Duration:    5,
				AspectRatio: "21:9",
				ProviderOptions: toapisMagiOptions(map[string]any{
					"generate_audio": false,
				}),
			}})
			if err != nil {
				t.Fatal(err)
			}
			body := manifestTestBody(t, create)
			assertToapisMagiFlatWhitelist(t, body)
			if body["video_generation_mode"] != "first_frame_image_to_video" || body["aspect_ratio"] != test.wantRatio {
				t.Fatalf("first frame body = %#v", body)
			}
			urls := body["image_urls"].([]any)
			if len(urls) != 1 || urls[0] != "https://cdn.example/start.png" {
				t.Fatalf("image_urls = %#v", body["image_urls"])
			}
			if body["last_frame_url"] != "https://cdn.example/end.png" {
				t.Fatalf("last_frame_url = %#v", body["last_frame_url"])
			}
			if _, exists := body["video_urls"]; exists {
				t.Fatalf("first frame body must omit video_urls: %#v", body)
			}
			if _, exists := body["audio_urls"]; exists {
				t.Fatalf("first frame body must omit audio_urls: %#v", body)
			}
		})
	}
}

func TestOfficialToapisMagiBuildsReferenceVideo(t *testing.T) {
	adapter := toapisMagiAdapter(t)
	request := GenerationRequest{
		Model:       "magi-2.5",
		Prompt:      "Keep the subject from the reference image, follow the camera movement from the reference video, and match the mood of the reference audio.",
		Duration:    30,
		AspectRatio: "16:9",
		Images: []MediaReference{
			{URL: "https://cdn.example/ref-2.png", Role: "reference_image", Order: 2},
			{URL: "https://cdn.example/ref-1.png", Role: "reference_image", Order: 1},
		},
		Videos: []MediaReference{{URL: "https://cdn.example/motion.mp4", Role: "reference_video"}},
		Audios: []MediaReference{{URL: "https://cdn.example/ambience.wav", Role: "reference_audio"}},
	}
	for index := 3; index <= 50; index++ {
		request.Images = append(request.Images, MediaReference{URL: "https://cdn.example/ref.png", Role: "reference_image", Order: index})
	}
	create, err := adapter.BuildCreate(context.Background(), RequestContext{Request: request})
	if err != nil {
		t.Fatal(err)
	}
	body := manifestTestBody(t, create)
	assertToapisMagiFlatWhitelist(t, body)
	if body["video_generation_mode"] != "reference_to_video" || body["duration"] != float64(30) || body["resolution"] != "1080p" {
		t.Fatalf("reference body = %#v", body)
	}
	if len(body["image_urls"].([]any)) != 50 || len(body["video_urls"].([]any)) != 1 || len(body["audio_urls"].([]any)) != 1 {
		t.Fatalf("reference media = %#v", body)
	}
	if _, exists := body["last_frame_url"]; exists {
		t.Fatalf("reference_to_video must omit last_frame_url: %#v", body)
	}
}

func TestOfficialToapisMagiValidatesConstraints(t *testing.T) {
	adapter := toapisMagiAdapter(t)
	first := MediaReference{URL: "https://cdn.example/first.png", Role: "first_frame"}
	last := MediaReference{URL: "https://cdn.example/last.png", Role: "last_frame"}
	ref := MediaReference{URL: "https://cdn.example/ref.png", Role: "reference_image"}
	video := MediaReference{URL: "https://cdn.example/ref.mp4", Role: "reference_video"}
	audio := MediaReference{URL: "https://cdn.example/ref.mp3", Role: "reference_audio"}
	for _, test := range []struct {
		name    string
		request GenerationRequest
	}{
		{"empty prompt", GenerationRequest{Model: "magi-2", Prompt: "   "}},
		{"magi-2 prompt too long", GenerationRequest{Model: "magi-2", Prompt: strings.Repeat("a", 8001)}},
		{"magi-2.5 prompt too long", GenerationRequest{Model: "magi-2.5", Prompt: strings.Repeat("a", 15001)}},
		{"duration too long", GenerationRequest{Model: "magi-2", Prompt: "test", Duration: 31}},
		{"bad aspect ratio", GenerationRequest{Model: "magi-2", Prompt: "test", AspectRatio: "4:5"}},
		{"explicit text mode with media", GenerationRequest{Model: "magi-2", Prompt: "test", Operation: "text_to_video", Images: []MediaReference{first}}},
		{"explicit first frame with reference image", GenerationRequest{Model: "magi-2", Prompt: "test", Operation: "first_frame_image_to_video", Images: []MediaReference{first, ref}}},
		{"explicit first frame with video", GenerationRequest{Model: "magi-2", Prompt: "test", Operation: "first_frame_image_to_video", Images: []MediaReference{first}, Videos: []MediaReference{video}}},
		{"reference with last frame", GenerationRequest{Model: "magi-2", Prompt: "test", Images: []MediaReference{last}, Audios: []MediaReference{audio}}},
		{"magi-2 too many images", GenerationRequest{Model: "magi-2", Prompt: "test", Images: []MediaReference{ref, ref, ref, ref, ref, ref, ref, ref, ref, ref, ref}}},
		{"magi-2.5 too many videos", GenerationRequest{Model: "magi-2.5", Prompt: "test", Videos: []MediaReference{video, video, video, video, video, video, video, video, video, video, video}}},
		{"negative seed", GenerationRequest{Model: "magi-2", Prompt: "test", ProviderOptions: toapisMagiOptions(map[string]any{"seed": -1})}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := adapter.BuildCreate(context.Background(), RequestContext{Request: test.request}); err == nil {
				t.Fatalf("expected validation error for %s", test.name)
			}
		})
	}
}

func TestOfficialToapisMagiParsesTaskAndResult(t *testing.T) {
	adapter := toapisMagiAdapter(t)
	created, err := adapter.ParseCreate(context.Background(), []byte(`{"id":"tsk_vid_01M840FXWTM23BKN1JR68C5XEM","object":"generation.task","model":"magi-2","status":"queued","progress":0,"created_at":1795575600}`))
	if err != nil || created.TaskID != "tsk_vid_01M840FXWTM23BKN1JR68C5XEM" || created.Status != StatusPending {
		t.Fatalf("created = %#v, err=%v", created, err)
	}
	poll, err := adapter.BuildPoll(context.Background(), PollContext{TaskID: created.TaskID})
	if err != nil || poll.Method != "GET" || poll.Path != "/v1/videos/generations/"+created.TaskID {
		t.Fatalf("poll = %#v, err=%v", poll, err)
	}
	state, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID}, []byte(`{"id":"tsk_vid_01M840FXWTM23BKN1JR68C5XEM","status":"completed","progress":100,"result":{"data":[{"url":"https://cdn.toapis.cn/videos/out.mp4"}]},"usage":{"charge_type":"per_second","output_seconds":5},"billing":{"status":"settled"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if state.Status != StatusSucceeded || state.Result == nil || len(state.Result.Videos) != 1 || state.Result.Videos[0].URL != "https://cdn.toapis.cn/videos/out.mp4" {
		t.Fatalf("state = %#v", state)
	}
	failed, err := adapter.ParsePoll(context.Background(), PollContext{TaskID: created.TaskID}, []byte(`{"id":"tsk_vid_01M840FXWTM23BKN1JR68C5XEM","status":"failed","error":{"code":"InvalidParameter","message":"bad mode"}}`))
	if err != nil || failed.Status != StatusFailed || failed.Message != "bad mode" {
		t.Fatalf("failed = %#v, err=%v", failed, err)
	}
}
