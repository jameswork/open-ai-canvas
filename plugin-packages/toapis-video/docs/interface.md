# ToAPIs Videos (Seedance 2.6) 接口字段

## 协议身份

- 插件 ID：`toapis-video`。
- Provider ID：`toapis-video`。
- 能力：`video`。
- 默认 Base URL：`https://toapis.cn`（国内用户；国际站改为 `https://toapis.com`）。
- 鉴权驱动：`bearer`，`Authorization: Bearer <token>`。
- 创建：`POST /v1/videos/generations`。
- 查询：`GET /v1/videos/generations/{{taskId}}`（ToAPIs 任务查询接口已确认；文本任务直接返回结果，图像和视频任务返回任务 ID 后按此端点查询）。
- 生命周期：异步任务，提交返回 `generation.task`，宿主按 task id 轮询至 `completed` / `failed`。
- 参考素材：需公网可访问 HTTP(S) URL，`requiresPublicMediaUrls=true`，宿主在请求前把用户素材转换为短期签名公网 URL；不接受 Base64、`asset://` 或本地路径。

## 配置字段

| 字段 | 类型 | 必填 | 含义 |
| --- | --- | --- | --- |
| `apiKey` | secret | 是 | ToAPIs API Key，以 `Authorization: Bearer` 发送。 |

## 统一字段映射

| 统一字段 | 类型 | 必填 | 上游映射 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | string | 是 | `model` | ToAPIs 公共模型名：Seedance 2.6 用 `seedance-2-6`，轻量版用 `seedance-2-6-flash`；两者共用本插件。 |
| `prompt` | string | 否 | `prompt` | 场景、镜头运动、主体动作、风格和声音氛围；引用素材使用“图片1”“视频1”“音频1”等标签。 |
| `duration` | integer | 否 | `duration` | 输出秒数 `4`–`30`；`-1` 表示模型自动选择。未传走上游默认 5 秒。 |
| `aspectRatio` | string | 否 | `aspect_ratio` | `21:9`、`16:9`、`4:3`、`1:1`、`3:4`、`9:16`、`adaptive`。编辑、延长和首尾帧任务必须 `adaptive`。 |
| `resolution` | string | 否 | `resolution` | 标准版 `720p`（默认）、`1080p`、`4k`；flash 版仅 `720p`、`1080p`。均不支持 `480p`，帧率固定 `24 fps`。 |
| `images` | media[] | 否 | `image_with_roles[].url / role` | 角色图片公网 URL，`role` 为 `first_frame`、`last_frame` 或 `reference_image`；标准版最多 30 张，flash 版最多 10 张。 |
| `videos` | media[] | 否 | `video_with_roles[].url / role` | 参考视频公网 URL，`role` 固定 `reference_video`；标准版最多 10 段，flash 版最多 5 段。 |
| `audios` | media[] | 否 | `audio_with_roles[].url / role` | 参考音频公网 URL，`role` 固定 `reference_audio`；标准版最多 10 段，flash 版最多 5 段。 |
| `providerOptions` | object | 否 | `providerOptions.toapis-video.*` | 厂商扩展字段，见下方「Provider 扩展键」。 |

## 上游请求模板逐字段清单

下表由插件请求模板生成，覆盖 body、query、headers 和 multipart 文件声明中的每个字段。

| 上游位置 | 值或转换表达式 |
| --- | --- |
| `create.method` | `"POST"` |
| `create.path` | `"/v1/videos/generations"` |
| `create.contentType` | `"application/json"` |
| `create.body.model` | `{"$ref":"request.model"}` |
| `create.body.prompt` | `{"$omitEmpty":{"$ref":"request.prompt"}}` |
| `create.body.duration` | `{"$omitEmpty":{"$if":{"condition":{"$ne":[{"$ref":"request.duration"},0]},"then":{"$ref":"request.duration"},"else":null}}}` |
| `create.body.aspect_ratio` | `{"$omitEmpty":{"$ref":"request.aspectRatio"}}` |
| `create.body.resolution` | `{"$omitEmpty":{"$ref":"request.resolution"}}` |
| `create.body.image_with_roles` | `{"$omitEmpty":{"$map":{"from":{"$sortByOrder":{"$ref":"request.images"}},"as":"media","in":{"url":{"$ref":"media.value"},"role":{"$coalesce":[{"$ref":"media.role"},"reference_image"]},"real_avatar_group_id":{"$omitEmpty":{"$ref":"media.metadata.real_avatar_group_id"}}}}}}` |
| `create.body.video_with_roles` | `{"$omitEmpty":{"$map":{"from":{"$sortByOrder":{"$ref":"request.videos"}},"as":"media","in":{"url":{"$ref":"media.value"},"role":{"$coalesce":[{"$ref":"media.role"},"reference_video"]},"real_avatar_group_id":{"$omitEmpty":{"$ref":"media.metadata.real_avatar_group_id"}}}}}}` |
| `create.body.audio_with_roles` | `{"$omitEmpty":{"$map":{"from":{"$sortByOrder":{"$ref":"request.audios"}},"as":"media","in":{"url":{"$ref":"media.value"},"role":{"$coalesce":[{"$ref":"media.role"},"reference_audio"]},"real_avatar_group_id":{"$omitEmpty":{"$ref":"media.metadata.real_avatar_group_id"}}}}}}` |
| `create.body.video_operation` | `{"$omitEmpty":{"$ref":"request.providerOptions.toapis-video.video_operation"}}` |
| `create.body.omni_reference_task_type` | `{"$omitEmpty":{"$ref":"request.providerOptions.toapis-video.omni_reference_task_type"}}` |
| `create.body.client_business_id` | `{"$omitEmpty":{"$ref":"request.providerOptions.toapis-video.client_business_id"}}` |
| `create.body.generate_audio` | `{"$omitEmpty":{"$ref":"request.providerOptions.toapis-video.generate_audio"}}` |
| `create.body.return_last_frame` | `{"$omitEmpty":{"$ref":"request.providerOptions.toapis-video.return_last_frame"}}` |
| `create.body.seed` | `{"$omitEmpty":{"$ref":"request.providerOptions.toapis-video.seed"}}` |
| `create.body.watermark` | `{"$omitEmpty":{"$ref":"request.providerOptions.toapis-video.watermark"}}` |
| `create.body.callback_url` | `{"$omitEmpty":{"$ref":"request.providerOptions.toapis-video.callback_url"}}` |
| `create.body.trace_id` | `{"$omitEmpty":{"$ref":"request.providerOptions.toapis-video.trace_id"}}` |
| `poll.method` | `"GET"` |
| `poll.path` | `"/v1/videos/generations/{{taskId}}"` |

## Provider 扩展键

`providerOptions.toapis-video` 命名空间下的扩展键，均仅在显式传值时发送：

| 扩展键 | 类型 | 含义 |
| --- | --- | --- |
| `video_operation` | string | `generate`、`edit`、`extend`；编辑和延长至少需要一个 `video_with_roles`。 |
| `omni_reference_task_type` | string | `auto`、`reference`、`edit`、`extend`；传入参考视频且不希望被判定为编辑时显式设 `reference`。 |
| `client_business_id` | string | 客户侧业务任务 ID，可用于 `GET /v1/videos/generations/{client_business_id}` 查询。 |
| `generate_audio` | boolean | 是否生成同步音频，上游默认 `true`。 |
| `return_last_frame` | boolean | 是否在结果中返回尾帧，默认 `false`。 |
| `seed` | integer | 随机种子，范围 `-1` ~ `2^32-1`。 |
| `watermark` | boolean | 是否添加水印，默认 `false`。 |
| `callback_url` | string | 任务完成 Webhook 地址。 |
| `trace_id` | string | 调用方链路追踪 ID。 |

动态模型或工作流允许使用文档声明的完整 `parameters/input/extra_body` 对象；该对象是协议本身的开放 schema，不会被宿主裁剪。

## 响应映射逐字段清单

下表由插件响应模板生成。

| 映射位置 | 上游路径或转换表达式 |
| --- | --- |
| `response.taskId` | `{"$coalesce":[{"$ref":"response.id"},{"$ref":"response.task_id"},{"$ref":"taskId"}]}` |
| `response.status` | `{"$coalesce":[{"$ref":"response.status"},"pending"]}` |
| `response.message` | `{"$coalesce":[{"$ref":"response.error.message"},{"$ref":"response.error.code"},{"$ref":"response.message"}]}` |
| `response.videos` | `{"$coalesce":[{"$map":{"from":{"$ref":"response.result.data"},"as":"item","in":{"$ref":"item.url"}}},{"$ref":"response.result.data.0.url"},{"$ref":"response.video_url"},{"$ref":"response.url"}]}` |
| `response.images` | `{"$coalesce":[{"$ref":"response.result.last_frame_url"},{"$ref":"response.last_frame_url"},{"$ref":"response.result.fallback_last_frame_url"},{"$ref":"response.fallback_last_frame_url"}]}` |
| `response.usage` | `{"$ref":"response.usage"}` |
| `response.errorPaths[0]` | `"error.code"` |
| `response.errorPaths[1]` | `"error.message"` |
| `response.messagePaths[0]` | `"error.message"` |
| `response.messagePaths[1]` | `"error.code"` |
| `response.resultEphemeral` | `true` |

## 响应与错误

- 提交返回 `generation.task`，`status` 为 `queued`、`in_progress`、`completed` 或 `failed`，宿主按统一词表归一化并持续轮询。
- 带图片、视频或音频素材的请求会在生成前自动审核；审核期间任务保持 `queued`，每轮素材准备默认最长 20 分钟。宿主视频轮询上限为 1 小时，能够覆盖该等待窗口。
- 成功完成后读取 `result.data[].url` 作为视频地址；`return_last_frame=true` 时读取 `last_frame_url` 作为尾帧图片。
- `resultEphemeral=true`：结果 URL 为短期地址，宿主在任务完成后立即下载并持久化。
- 失败时从 `error.code` / `error.message` 读取原因（例如 `InvalidParameter.TaskTypeConstraint`），保持失败语义，不把 HTTP 200 包装成成功。

## 参数约束

插件清单内置以下校验，提前拦截非法组合：

- 标准版：图片最多 30 张、参考视频最多 10 段、参考音频最多 10 段，总素材最多 50 个；分辨率 `720p` / `1080p` / `4k`。
- flash 版（模型名包含 `seedance-2-6-flash`）：图片最多 10 张、参考视频最多 5 段、参考音频最多 5 段，总素材最多 20 个；分辨率仅 `720p` / `1080p`，不支持 `4k`。
- 画幅仅 `21:9` / `16:9` / `4:3` / `1:1` / `3:4` / `9:16` / `adaptive`。
- 时长为 `4`–`30` 或 `-1`；未传时省略该字段，由上游默认生成 5 秒并按最大 30 秒预扣费。
- 首尾帧（`first_frame` / `last_frame`）与参考图（`reference_image`）不能混用。
- `video_operation` 为 `edit` 或 `extend` 时，`aspectRatio` 必须为 `adaptive`。

## 兼容边界与实测提醒

1. **本包只代表 ToAPIs OpenAI 风格异步视频任务协议**（`POST /v1/videos/generations` + `GET /v1/videos/generations/{task_id}`）。与同品牌的 `toapis-image`（`/v1/images/generations`）能力不同，不能按模型名混用；官方 Volcengine Ark 原生接口或其他网关包装也必须使用独立插件。
2. **同一插件覆盖 `seedance-2-6` 与 `seedance-2-6-flash`**：两者端点、鉴权、字段和响应结构一致，差异只有素材上限（20 vs 50）和分辨率（无 `4k` vs 支持 `4k`）。清单按模型名中是否包含 `seedance-2-6-flash` 自动收紧校验；如果渠道把模型别名改成不含该字样的名字，flash 的收紧校验不会生效，需在渠道说明里保留 `seedance-2-6-flash` 字样或自行控制参数。
3. **成功响应层级建议实测核验**：查询端点已由官方文档确认；当前响应映射读取 `result.data[].url` 作为视频地址、`last_frame_url` / `fallback_last_frame_url` 作为尾帧。上线前用真实已完成任务确认这些字段的实际层级，以及 `fallback_url` 是否随响应返回。
4. **`fallback_url` 不参与自动回退**：文档说明主地址无法访问时再使用可选的 `fallback_url`。当前映射优先读取 `result.data[].url`；宿主下载器不会在主地址失效时自动改读备用字段。
5. **不使用宿主的参考图编号绑定**：Seedance 2.6 的提示词引用是跨图片 / 视频 / 音频统一编号（“图片1”“视频1”“音频1”），现有 `videoReferences` 布局只处理单一图片数组，因此本插件不声明 `videoReferences`，请在提示词中自行按素材顺序引用。
6. **统一 `generateAudio` / `watermark` 布尔开关不使用**：声明式表达式中未传布尔值为 `false`，无法与显式 `false` 区分，而 `generate_audio` 上游默认为 `true`。这两个字段以及 `seed` 等扩展项统一通过 `providerOptions.toapis-video` 透传，缺省时省略并沿用上游默认值。
7. 首尾帧任务与编辑/延长任务必须 `aspect_ratio=adaptive`；编辑任务 `duration=-1` 且输入视频需为 4–30 秒；`image_urls` 兼容字段不使用，统一走 `image_with_roles`。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "toapis-video",
  "name": "ToAPIs Videos (Seedance 2.6)",
  "version": "1.0.1",
  "author": "影策社区",
  "description": "ToAPIs 异步视频生成协议插件（Seedance 2.6，seedance-2-6），宿主统一鉴权、轮询与资源持久化。",
  "permissions": [
    "generation.run",
    "media.read"
  ],
  "configuration": {
    "fields": [
      {
        "name": "apiKey",
        "type": "secret",
        "label": "API Key",
        "required": true
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "toapis-video",
        "label": "ToAPIs Videos (Seedance 2.6)",
        "capabilities": [
          "video"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://toapis.cn",
        "requiresPublicMediaUrls": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "ToAPIs 公共模型名，Seedance 2.6 使用 seedance-2-6。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": false,
            "mapping": "prompt",
            "description": "场景、镜头运动、主体动作、风格和声音氛围；引用素材使用“图片1”“视频1”“音频1”等标签。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "duration",
            "description": "输出秒数 4–30，-1 表示自动时长；未传走上游默认 5 秒。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "aspect_ratio",
            "description": "21:9、16:9、4:3、1:1、3:4、9:16、adaptive；编辑、延长和首尾帧任务必须为 adaptive。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "description": "720p（默认）、1080p、4k；不支持 480p。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "image_with_roles[].url / role",
            "description": "角色图片公网 URL，role 为 first_frame、last_frame 或 reference_image，最多 30 张。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "video_with_roles[].url / role",
            "description": "参考视频公网 URL，role 固定为 reference_video，最多 10 段。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "audio_with_roles[].url / role",
            "description": "参考音频公网 URL，role 固定为 reference_audio，最多 10 段。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "providerOptions.toapis-video",
            "description": "命名空间扩展键：video_operation、omni_reference_task_type、client_business_id、generate_audio、return_last_frame、seed、watermark、callback_url、trace_id。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                30
              ]
            },
            "message": "ToAPIs Seedance 2.6 最多支持 30 张图片"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.videos"
                  }
                },
                10
              ]
            },
            "message": "ToAPIs Seedance 2.6 最多支持 10 段参考视频"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.audios"
                  }
                },
                10
              ]
            },
            "message": "ToAPIs Seedance 2.6 最多支持 10 段参考音频"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$add": [
                    {
                      "$len": {
                        "$ref": "request.images"
                      }
                    },
                    {
                      "$len": {
                        "$ref": "request.videos"
                      }
                    },
                    {
                      "$len": {
                        "$ref": "request.audios"
                      }
                    }
                  ]
                },
                50
              ]
            },
            "message": "ToAPIs Seedance 2.6 单次请求总计最多 50 个参考素材"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$countMatches": [
                        {
                          "$ref": "request.model"
                        },
                        "(?i)seedance-2-6-flash"
                      ]
                    },
                    0
                  ]
                },
                {
                  "$and": [
                    {
                      "$lte": [
                        {
                          "$len": {
                            "$ref": "request.images"
                          }
                        },
                        10
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$len": {
                            "$ref": "request.videos"
                          }
                        },
                        5
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$len": {
                            "$ref": "request.audios"
                          }
                        },
                        5
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$add": [
                            {
                              "$len": {
                                "$ref": "request.images"
                              }
                            },
                            {
                              "$len": {
                                "$ref": "request.videos"
                              }
                            },
                            {
                              "$len": {
                                "$ref": "request.audios"
                              }
                            }
                          ]
                        },
                        20
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "ToAPIs Seedance 2.6 flash 单次最多 20 个参考素材：图片 10 张、视频 5 段、音频 5 段"
          },
          {
            "assert": {
              "$in": [
                {
                  "$coalesce": [
                    {
                      "$ref": "request.resolution"
                    },
                    "720p"
                  ]
                },
                [
                  "720p",
                  "1080p",
                  "4k"
                ]
              ]
            },
            "message": "ToAPIs Seedance 2.6 仅支持 720p、1080p、4k 分辨率，不支持 480p"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$countMatches": [
                        {
                          "$ref": "request.model"
                        },
                        "(?i)seedance-2-6-flash"
                      ]
                    },
                    0
                  ]
                },
                {
                  "$in": [
                    {
                      "$coalesce": [
                        {
                          "$ref": "request.resolution"
                        },
                        "720p"
                      ]
                    },
                    [
                      "720p",
                      "1080p"
                    ]
                  ]
                }
              ]
            },
            "message": "ToAPIs Seedance 2.6 flash 仅支持 720p、1080p 分辨率，不支持 4k 和 480p"
          },
          {
            "assert": {
              "$in": [
                {
                  "$coalesce": [
                    {
                      "$ref": "request.aspectRatio"
                    },
                    "16:9"
                  ]
                },
                [
                  "21:9",
                  "16:9",
                  "4:3",
                  "1:1",
                  "3:4",
                  "9:16",
                  "adaptive"
                ]
              ]
            },
            "message": "ToAPIs Seedance 2.6 画幅仅支持 21:9、16:9、4:3、1:1、3:4、9:16、adaptive"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$ref": "request.duration"
                    },
                    0
                  ]
                },
                {
                  "$eq": [
                    {
                      "$ref": "request.duration"
                    },
                    -1
                  ]
                },
                {
                  "$and": [
                    {
                      "$gte": [
                        {
                          "$ref": "request.duration"
                        },
                        4
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$ref": "request.duration"
                        },
                        30
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "ToAPIs Seedance 2.6 时长需为 4–30 秒或 -1（自动时长）"
          },
          {
            "assert": {
              "$not": {
                "$and": [
                  {
                    "$gt": [
                      {
                        "$len": {
                          "$filter": {
                            "from": {
                              "$ref": "request.images"
                            },
                            "as": "media",
                            "where": {
                              "$in": [
                                {
                                  "$ref": "media.role"
                                },
                                [
                                  "first_frame",
                                  "last_frame"
                                ]
                              ]
                            }
                          }
                        }
                      },
                      0
                    ]
                  },
                  {
                    "$gt": [
                      {
                        "$len": {
                          "$filter": {
                            "from": {
                              "$ref": "request.images"
                            },
                            "as": "media",
                            "where": {
                              "$eq": [
                                {
                                  "$ref": "media.role"
                                },
                                "reference_image"
                              ]
                            }
                          }
                        }
                      },
                      0
                    ]
                  }
                ]
              }
            },
            "message": "ToAPIs Seedance 2.6 首尾帧模式与参考图模式不能混用"
          },
          {
            "assert": {
              "$not": {
                "$and": [
                  {
                    "$in": [
                      {
                        "$coalesce": [
                          {
                            "$ref": "request.providerOptions.toapis-video.video_operation"
                          },
                          "generate"
                        ]
                      },
                      [
                        "edit",
                        "extend"
                      ]
                    ]
                  },
                  {
                    "$ne": [
                      {
                        "$ref": "request.aspectRatio"
                      },
                      "adaptive"
                    ]
                  }
                ]
              }
            },
            "message": "ToAPIs Seedance 2.6 视频编辑和延长任务必须设置 aspect_ratio=adaptive"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/v1/videos/generations",
          "contentType": "application/json",
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "prompt": {
              "$omitEmpty": {
                "$ref": "request.prompt"
              }
            },
            "duration": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$ne": [
                      {
                        "$ref": "request.duration"
                      },
                      0
                    ]
                  },
                  "then": {
                    "$ref": "request.duration"
                  },
                  "else": null
                }
              }
            },
            "aspect_ratio": {
              "$omitEmpty": {
                "$ref": "request.aspectRatio"
              }
            },
            "resolution": {
              "$omitEmpty": {
                "$ref": "request.resolution"
              }
            },
            "image_with_roles": {
              "$omitEmpty": {
                "$map": {
                  "from": {
                    "$sortByOrder": {
                      "$ref": "request.images"
                    }
                  },
                  "as": "media",
                  "in": {
                    "url": {
                      "$ref": "media.value"
                    },
                    "role": {
                      "$coalesce": [
                        {
                          "$ref": "media.role"
                        },
                        "reference_image"
                      ]
                    },
                    "real_avatar_group_id": {
                      "$omitEmpty": {
                        "$ref": "media.metadata.real_avatar_group_id"
                      }
                    }
                  }
                }
              }
            },
            "video_with_roles": {
              "$omitEmpty": {
                "$map": {
                  "from": {
                    "$sortByOrder": {
                      "$ref": "request.videos"
                    }
                  },
                  "as": "media",
                  "in": {
                    "url": {
                      "$ref": "media.value"
                    },
                    "role": {
                      "$coalesce": [
                        {
                          "$ref": "media.role"
                        },
                        "reference_video"
                      ]
                    },
                    "real_avatar_group_id": {
                      "$omitEmpty": {
                        "$ref": "media.metadata.real_avatar_group_id"
                      }
                    }
                  }
                }
              }
            },
            "audio_with_roles": {
              "$omitEmpty": {
                "$map": {
                  "from": {
                    "$sortByOrder": {
                      "$ref": "request.audios"
                    }
                  },
                  "as": "media",
                  "in": {
                    "url": {
                      "$ref": "media.value"
                    },
                    "role": {
                      "$coalesce": [
                        {
                          "$ref": "media.role"
                        },
                        "reference_audio"
                      ]
                    },
                    "real_avatar_group_id": {
                      "$omitEmpty": {
                        "$ref": "media.metadata.real_avatar_group_id"
                      }
                    }
                  }
                }
              }
            },
            "video_operation": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.toapis-video.video_operation"
              }
            },
            "omni_reference_task_type": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.toapis-video.omni_reference_task_type"
              }
            },
            "client_business_id": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.toapis-video.client_business_id"
              }
            },
            "generate_audio": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.toapis-video.generate_audio"
              }
            },
            "return_last_frame": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.toapis-video.return_last_frame"
              }
            },
            "seed": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.toapis-video.seed"
              }
            },
            "watermark": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.toapis-video.watermark"
              }
            },
            "callback_url": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.toapis-video.callback_url"
              }
            },
            "trace_id": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.toapis-video.trace_id"
              }
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/v1/videos/generations/{{taskId}}"
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.id"
              },
              {
                "$ref": "response.task_id"
              },
              {
                "$ref": "taskId"
              }
            ]
          },
          "status": {
            "$coalesce": [
              {
                "$ref": "response.status"
              },
              "pending"
            ]
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.error.message"
              },
              {
                "$ref": "response.error.code"
              },
              {
                "$ref": "response.message"
              }
            ]
          },
          "videos": {
            "$coalesce": [
              {
                "$map": {
                  "from": {
                    "$ref": "response.result.data"
                  },
                  "as": "item",
                  "in": {
                    "$ref": "item.url"
                  }
                }
              },
              {
                "$ref": "response.result.data.0.url"
              },
              {
                "$ref": "response.video_url"
              },
              {
                "$ref": "response.url"
              }
            ]
          },
          "images": {
            "$coalesce": [
              {
                "$ref": "response.result.last_frame_url"
              },
              {
                "$ref": "response.last_frame_url"
              },
              {
                "$ref": "response.result.fallback_last_frame_url"
              },
              {
                "$ref": "response.fallback_last_frame_url"
              }
            ]
          },
          "usage": {
            "$ref": "response.usage"
          },
          "errorPaths": [
            "error.code",
            "error.message"
          ],
          "messagePaths": [
            "error.message",
            "error.code"
          ],
          "resultEphemeral": true
        }
      }
    ]
  },
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>"
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
