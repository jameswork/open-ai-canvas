# ToAPIs Videos (Seedance 2.6)

该目录是独立官方协议插件源码。后端从生成的 `toapis-video.yingce-plugin` 包加载，不依赖系统内置 `host:` 适配器。

适配 [ToAPIs](https://docs.toapis.cn) 的视频生成异步任务接口（`POST /v1/videos/generations` + `GET /v1/videos/generations/{task_id}`），覆盖 Seedance 2.6（`seedance-2-6`）文生视频、首尾帧图生视频、视频编辑、视频延长与多模态参考生视频。鉴权、私网校验、轮询、结果下载与计费由宿主统一负责。

国内站默认 `https://toapis.cn`；国际站需在渠道中把 Base URL 改为 `https://toapis.com`。

完整接口见 [docs/interface.md](docs/interface.md)。
