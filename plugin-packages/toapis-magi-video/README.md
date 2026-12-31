# ToAPIs Videos (MAGI-2 / MAGI-2.5)

该目录是独立官方协议插件源码。后端从生成的 `toapis-magi-video.yingce-plugin` 包加载，不依赖系统内置 `host:` 适配器。

适配 [ToAPIs](https://docs.toapis.cn) 的 MAGI-2 与 MAGI-2.5 视频生成异步任务接口（`POST /v1/videos/generations` + `GET /v1/videos/generations/{{taskId}}`），覆盖文生视频（`text_to_video`）、首尾帧图生视频（`first_frame_image_to_video`）与多模态参考生视频（`reference_to_video`）。鉴权、私网校验、轮询、结果下载与计费由宿主统一负责。

- 平台模型名：`magi-2`、`magi-2.5`，使用同一模型名与顶层 `video_generation_mode` 区分模式。
- 输出固定 `1080p` MP4，默认同步生成音频；时长 `4-30` 秒整数，按成功输出秒数计费。
- Base URL 默认 `https://api.toapis.cn`（国内站）；国际站可在渠道中改为 `https://api.toapis.com`，其他 ToAPIs 域名按渠道配置生效。
- 严格扁平 JSON 白名单：所有模式 `prompt` 必填，未使用的媒体字段一律省略，不接受嵌套对象、空数组或旧参数别名。

可选 `providerOptions.toapis-magi-video` 字段：`generate_audio`（bool）、`seed`（0–2147483647，支持 0）、`client_business_id`、`webhook`（或 `callback_url`）。

完整接口见 [docs/interface.md](docs/interface.md)。
