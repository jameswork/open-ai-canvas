package app

import (
	"os"
	"path/filepath"
	"testing"

	protocolcontract "yingce/backend/internal/protocol"
)

// 验证 MAGI-2 / 2.5 插件在后台保存通用渠道配置（含默认 480p）时不触发分辨率校验失败。
func TestToapisMagiPluginAcceptsGenericVideoProfileOnSave(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "plugin-packages", "toapis-magi-video.yingce-plugin"))
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := protocolcontract.ParsePluginPackage(data)
	if err != nil {
		t.Fatal(err)
	}
	provider := pkg.Manifest.Contributes.Providers[0]
	metadata := protocolcontract.Metadata{
		ID:           provider.ID,
		VideoModes:   provider.VideoModes,
		VideoOutputs: provider.VideoOutputs,
	}
	video := &VideoCapabilityConfig{
		Operations:  []string{"text_to_video", "image_to_video"},
		Resolutions: []string{"480p", "720p", "1080p"},
		Ratios:      []string{"21:9", "16:9", "4:3", "1:1", "3:4", "9:16"},
		Duration:    VideoDurationConfig{Selection: "range", Min: 1, Max: 15},
		ModeLimits: map[string]protocolcontract.VideoModeLimit{
			"text_to_video":  provider.VideoModes["magi-2"]["text_to_video"],
			"image_to_video": provider.VideoModes["magi-2"]["image_to_video"],
		},
	}
	for _, model := range []string{"magi-2", "magi-2.5"} {
		if err := validateDeclaredVideoProfile(video, metadata, model); err != nil {
			t.Fatalf("%s save rejected: %v", model, err)
		}
	}
}
