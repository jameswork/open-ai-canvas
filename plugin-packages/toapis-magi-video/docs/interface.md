# ToAPIs MAGI-2 / MAGI-2.5 视频生成接口

## 概览

| 项目 | 说明 |
| --- | --- |
| 提交 | `POST /v1/videos/generations` |
| 查询 | `GET /v1/videos/generations/{task_id}` |
| 鉴权 | `Authorization: Bearer <token>`（由渠道 API Key 提供） |
| 输出 | `1080p` MP4，`result.data[0].url`，默认含同步原生音频 |
| 状态 | `queued`、`in_progress`、`completed`、`failed` |
| 计费 | 按成功输出视频秒数，`per_second`；`magi-2.5` 传入 `video_urls` 时服务端另按参考视频总时长计费 |

## 模式选择

宿主通过 `bindings.mode` 自动选择上游 `video_generation_mode`，也可由 `operation` 显式指定：

1. `reference_to_video`：显式 `reference_to_video`，或传入参考视频、参考音频、`reference_image` 角色图片、超过 1 张首帧图片。
2. `first_frame_image_to_video`：显式 `image_to_video` / `first_frame_image_to_video`，或存在 `first_frame` / `last_frame` 角色图片。
3. `text_to_video`：无媒体输入的默认模式。

## 参数映射

| 宿主参数 | 上游字段 | 说明 |
| --- | --- | --- |
| `model` | `model` | `magi-2` 或 `magi-2.5` |
| `prompt` | `prompt` | 所有模式必填非空；`magi-2` 1–8000 字符，`magi-2.5` 1–15000 字符 |
| `operation` / 素材 | `video_generation_mode` | 不按素材自动猜模式的逻辑由插件按素材角色推断 |
| `duration` | `duration` | 4–30 秒整数，缺省由上游使用默认 5 秒 |
| `aspectRatio` | `aspect_ratio` | 21:9、16:9、4:3、1:1、3:4、9:16；`magi-2.5` 首尾帧模式自动把 21:9 调整为 16:9 |
| `resolution` | `resolution` | 固定下发 `1080p`，避免宿主通用默认档（如 480p/720p）被上游拒绝 |
| `output.generateAudio` / `providerOptions.toapis-magi-video.generate_audio` | `generate_audio` | 显式 `false` 生成静音视频，计费口径不变 |
| `providerOptions.toapis-magi-video.seed` | `seed` | 0–2147483647，支持显式 `0` |
| `first_frame` 图片 | `image_urls` | 首尾帧模式恰好 1 张作为首帧 |
| `last_frame` 图片 | `last_frame_url` | 仅首尾帧模式允许 |
| `reference_image` / 参考模式图片 | `image_urls` | `magi-2` 1–10 张，`magi-2.5` 1–50 张 |
| `videos` | `video_urls` | 仅参考模式；`magi-2` 1–5 段，`magi-2.5` 1–10 段 |
| `audios` | `audio_urls` | 仅参考模式；`magi-2` 1–5 段，`magi-2.5` 1–10 段 |
| `providerOptions.toapis-magi-video.client_business_id` | `client_business_id` | 业务标识，可用于状态查询 |
| `providerOptions.toapis-magi-video.webhook` / `callback_url` | `webhook` | 任务完成回调地址 |

未使用的媒体字段通过 `$omitEmpty` 完全省略；禁止传空数组 `[]` 或 `null`。插件仅声明 `videoModes`（`ratios` 为宿主通用六档并集）、不声明 `videoOutputs`，因此后台编辑模型时不会因为宿主通用分辨率默认值（如 `480p`）触发 `当前插件版本的该型号不支持分辨率 480p` 的保存校验；实际请求固定下发 `1080p`，`duration` 归一化到 `4-30` 秒，且 `magi-2.5` 首尾帧模式的 `21:9` 自动调整为 `16:9`。

## 渠道配置提示

- 国内站 Base URL 默认 `https://api.toapis.cn`；若中转站使用 `https://toapis.cn` 或 `https://api.toapis.com`，在渠道设置中调整 Base URL。文档「开放范围」与「Base URL」段落存在域名差异，以实际中转站可访问域名为准。
- 建议把模型名分别配置为 `magi-2` 和 `magi-2.5`，插件按模型名应用各自的素材数量、提示词长度和首尾帧比例限制。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "toapis-magi-video",
  "name": "ToAPIs Videos (MAGI-2 / MAGI-2.5)",
  "version": "1.0.0",
  "author": "影策社区",
  "description": "ToAPIs MAGI-2 / MAGI-2.5 视频生成异步任务协议插件：文生视频、首尾帧图生视频与多模态参考生视频。",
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
        "id": "toapis-magi-video",
        "label": "ToAPIs Videos (MAGI-2 / MAGI-2.5)",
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
        "baseUrl": "https://api.toapis.cn",
        "requiresPublicMediaUrls": true,
        "detachedPolling": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "videoModes": {
          "magi-2": {
            "text_to_video": {
              "maxImages": 0,
              "inputRoles": [],
              "ratios": [
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            },
            "image_to_video": {
              "maxImages": 2,
              "inputRoles": [
                "first_frame",
                "last_frame"
              ],
              "ratios": [
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            },
            "first_frame_image_to_video": {
              "maxImages": 2,
              "inputRoles": [
                "first_frame",
                "last_frame"
              ],
              "ratios": [
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            },
            "reference_to_video": {
              "maxImages": 10,
              "inputRoles": [
                "first_frame",
                "last_frame",
                "reference_image",
                "reference_video",
                "reference_audio"
              ],
              "ratios": [
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            }
          },
          "magi-2.5": {
            "text_to_video": {
              "maxImages": 0,
              "inputRoles": [],
              "ratios": [
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            },
            "image_to_video": {
              "maxImages": 2,
              "inputRoles": [
                "first_frame",
                "last_frame"
              ],
              "ratios": [
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            },
            "first_frame_image_to_video": {
              "maxImages": 2,
              "inputRoles": [
                "first_frame",
                "last_frame"
              ],
              "ratios": [
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            },
            "reference_to_video": {
              "maxImages": 50,
              "inputRoles": [
                "first_frame",
                "last_frame",
                "reference_image",
                "reference_video",
                "reference_audio"
              ],
              "ratios": [
                "21:9",
                "16:9",
                "4:3",
                "1:1",
                "3:4",
                "9:16"
              ]
            }
          }
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "magi-2 或 magi-2.5。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "所有模式均必填，去首尾空白后 1-8000（magi-2）或 1-15000（magi-2.5）字符。"
          },
          {
            "name": "operation",
            "type": "string",
            "required": false,
            "mapping": "video_generation_mode",
            "description": "可选 text_to_video / image_to_video / first_frame_image_to_video / reference_to_video；有媒体时按素材自动选择上游模式。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "image_urls / last_frame_url",
            "description": "首帧、尾帧或参考图，按 role 分流。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "video_urls",
            "description": "多模态参考视频，仅 reference_to_video 模式可用。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "audio_urls",
            "description": "多模态参考音频，仅 reference_to_video 模式可用。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "duration",
            "description": "4-30 秒整数，默认 5，按成功输出秒数计费。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "aspect_ratio",
            "description": "21:9 / 16:9 / 4:3 / 1:1 / 3:4 / 9:16；magi-2.5 首尾帧模式不支持 21:9。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "description": "仅支持 1080p，请求固定下发 1080p。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "required": false,
            "mapping": "generate_audio / seed / client_business_id / webhook",
            "description": "以 toapis-magi-video 为键传入 generate_audio、seed、client_business_id、webhook 或 callback_url。"
          }
        ],
        "requestBindings": [
          {
            "name": "isMagi25",
            "value": {
              "$eq": [
                {
                  "$lower": {
                    "$trim": {
                      "$ref": "request.model"
                    }
                  }
                },
                "magi-2.5"
              ]
            }
          },
          {
            "name": "promptLimit",
            "value": {
              "$if": {
                "condition": {
                  "$ref": "bindings.isMagi25"
                },
                "then": 15000,
                "else": 8000
              }
            }
          },
          {
            "name": "maxImages",
            "value": {
              "$if": {
                "condition": {
                  "$ref": "bindings.isMagi25"
                },
                "then": 50,
                "else": 10
              }
            }
          },
          {
            "name": "maxVideos",
            "value": {
              "$if": {
                "condition": {
                  "$ref": "bindings.isMagi25"
                },
                "then": 10,
                "else": 5
              }
            }
          },
          {
            "name": "maxAudios",
            "value": {
              "$if": {
                "condition": {
                  "$ref": "bindings.isMagi25"
                },
                "then": 10,
                "else": 5
              }
            }
          },
          {
            "name": "frameImages",
            "value": {
              "$filter": {
                "from": {
                  "$sortByOrder": {
                    "$ref": "request.images"
                  }
                },
                "as": "media",
                "where": {
                  "$in": [
                    {
                      "$ref": "media.role"
                    },
                    [
                      "first_frame",
                      ""
                    ]
                  ]
                }
              }
            }
          },
          {
            "name": "lastFrameImages",
            "value": {
              "$filter": {
                "from": {
                  "$sortByOrder": {
                    "$ref": "request.images"
                  }
                },
                "as": "media",
                "where": {
                  "$in": [
                    {
                      "$ref": "media.role"
                    },
                    [
                      "last_frame"
                    ]
                  ]
                }
              }
            }
          },
          {
            "name": "referenceImages",
            "value": {
              "$filter": {
                "from": {
                  "$sortByOrder": {
                    "$ref": "request.images"
                  }
                },
                "as": "media",
                "where": {
                  "$in": [
                    {
                      "$ref": "media.role"
                    },
                    [
                      "reference_image",
                      "reference"
                    ]
                  ]
                }
              }
            }
          },
          {
            "name": "mode",
            "value": {
              "$switch": {
                "cases": [
                  {
                    "when": {
                      "$eq": [
                        {
                          "$ref": "request.operation"
                        },
                        "text_to_video"
                      ]
                    },
                    "then": "text_to_video"
                  },
                  {
                    "when": {
                      "$in": [
                        {
                          "$ref": "request.operation"
                        },
                        [
                          "image_to_video",
                          "first_frame_image_to_video"
                        ]
                      ]
                    },
                    "then": "first_frame_image_to_video"
                  },
                  {
                    "when": {
                      "$or": [
                        {
                          "$eq": [
                            {
                              "$ref": "request.operation"
                            },
                            "reference_to_video"
                          ]
                        },
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$ref": "request.videos"
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$ref": "request.audios"
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$ref": "bindings.referenceImages"
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$ref": "bindings.frameImages"
                              }
                            },
                            1
                          ]
                        }
                      ]
                    },
                    "then": "reference_to_video"
                  },
                  {
                    "when": {
                      "$or": [
                        {
                          "$eq": [
                            {
                              "$ref": "request.operation"
                            },
                            "image_to_video"
                          ]
                        },
                        {
                          "$eq": [
                            {
                              "$ref": "request.operation"
                            },
                            "first_frame_image_to_video"
                          ]
                        },
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$ref": "bindings.frameImages"
                              }
                            },
                            0
                          ]
                        },
                        {
                          "$gt": [
                            {
                              "$len": {
                                "$ref": "bindings.lastFrameImages"
                              }
                            },
                            0
                          ]
                        }
                      ]
                    },
                    "then": "first_frame_image_to_video"
                  }
                ],
                "default": "text_to_video"
              }
            }
          },
          {
            "name": "operation",
            "value": {
              "$ref": "bindings.mode"
            }
          },
          {
            "name": "firstFrameURL",
            "value": {
              "$first": {
                "$map": {
                  "from": {
                    "$ref": "bindings.frameImages"
                  },
                  "as": "media",
                  "in": {
                    "$ref": "media.value"
                  }
                }
              }
            }
          },
          {
            "name": "lastFrameURL",
            "value": {
              "$first": {
                "$map": {
                  "from": {
                    "$ref": "bindings.lastFrameImages"
                  },
                  "as": "media",
                  "in": {
                    "$ref": "media.value"
                  }
                }
              }
            }
          },
          {
            "name": "referenceImageURLs",
            "value": {
              "$map": {
                "from": {
                  "$sortByOrder": {
                    "$ref": "request.images"
                  }
                },
                "as": "media",
                "in": {
                  "$ref": "media.value"
                }
              }
            }
          },
          {
            "name": "videoURLs",
            "value": {
              "$map": {
                "from": {
                  "$sortByOrder": {
                    "$ref": "request.videos"
                  }
                },
                "as": "media",
                "in": {
                  "$ref": "media.value"
                }
              }
            }
          },
          {
            "name": "audioURLs",
            "value": {
              "$map": {
                "from": {
                  "$sortByOrder": {
                    "$ref": "request.audios"
                  }
                },
                "as": "media",
                "in": {
                  "$ref": "media.value"
                }
              }
            }
          },
          {
            "name": "safeDuration",
            "value": {
              "$if": {
                "condition": {
                  "$gt": [
                    {
                      "$ref": "request.duration"
                    },
                    0
                  ]
                },
                "then": {
                  "$min": [
                    {
                      "$max": [
                        {
                          "$ref": "request.duration"
                        },
                        4
                      ]
                    },
                    30
                  ]
                },
                "else": null
              }
            }
          },
          {
            "name": "safeAspectRatio",
            "value": {
              "$if": {
                "condition": {
                  "$and": [
                    {
                      "$eq": [
                        {
                          "$ref": "bindings.mode"
                        },
                        "first_frame_image_to_video"
                      ]
                    },
                    {
                      "$eq": [
                        {
                          "$ref": "request.aspectRatio"
                        },
                        "21:9"
                      ]
                    },
                    {
                      "$ref": "bindings.isMagi25"
                    }
                  ]
                },
                "then": "16:9",
                "else": {
                  "$ref": "request.aspectRatio"
                }
              }
            }
          }
        ],
        "validations": [
          {
            "assert": {
              "$and": [
                {
                  "$gt": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.prompt"
                        }
                      }
                    },
                    0
                  ]
                },
                {
                  "$lte": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.prompt"
                        }
                      }
                    },
                    {
                      "$ref": "bindings.promptLimit"
                    }
                  ]
                }
              ]
            },
            "message": "MAGI-2 / 2.5 · prompt 必填且去首尾空白后不超过长度上限（magi-2 为 8000，magi-2.5 为 15000 字符）。"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$ref": "request.output.duration"
                    },
                    null
                  ]
                },
                {
                  "$and": [
                    {
                      "$gte": [
                        {
                          "$ref": "request.output.duration"
                        },
                        0
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$ref": "request.output.duration"
                        },
                        30
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "MAGI-2 / 2.5 · 视频时长仅支持 4-30 秒整数。"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$ref": "request.output.aspectRatio"
                    },
                    null
                  ]
                },
                {
                  "$eq": [
                    {
                      "$ref": "request.output.aspectRatio"
                    },
                    ""
                  ]
                },
                {
                  "$in": [
                    {
                      "$ref": "request.output.aspectRatio"
                    },
                    [
                      "21:9",
                      "16:9",
                      "4:3",
                      "1:1",
                      "3:4",
                      "9:16"
                    ]
                  ]
                }
              ]
            },
            "message": "MAGI-2 / 2.5 · 画面比例仅支持 21:9、16:9、4:3、1:1、3:4、9:16。"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$ref": "request.providerOptions.toapis-magi-video.seed"
                    },
                    null
                  ]
                },
                {
                  "$and": [
                    {
                      "$gte": [
                        {
                          "$ref": "request.providerOptions.toapis-magi-video.seed"
                        },
                        0
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$ref": "request.providerOptions.toapis-magi-video.seed"
                        },
                        2147483647
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "MAGI-2 / 2.5 · seed 仅支持 0-2147483647 的整数。"
          },
          {
            "assert": {
              "$if": {
                "condition": {
                  "$eq": [
                    {
                      "$ref": "bindings.mode"
                    },
                    "text_to_video"
                  ]
                },
                "then": {
                  "$and": [
                    {
                      "$eq": [
                        {
                          "$len": {
                            "$ref": "request.images"
                          }
                        },
                        0
                      ]
                    },
                    {
                      "$eq": [
                        {
                          "$len": {
                            "$ref": "request.videos"
                          }
                        },
                        0
                      ]
                    },
                    {
                      "$eq": [
                        {
                          "$len": {
                            "$ref": "request.audios"
                          }
                        },
                        0
                      ]
                    }
                  ]
                },
                "else": true
              }
            },
            "message": "MAGI-2 / 2.5 · 文生视频模式不得传入图片、视频或音频素材。"
          },
          {
            "assert": {
              "$if": {
                "condition": {
                  "$eq": [
                    {
                      "$ref": "bindings.mode"
                    },
                    "first_frame_image_to_video"
                  ]
                },
                "then": {
                  "$and": [
                    {
                      "$eq": [
                        {
                          "$len": {
                            "$ref": "bindings.frameImages"
                          }
                        },
                        1
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$len": {
                            "$ref": "bindings.lastFrameImages"
                          }
                        },
                        1
                      ]
                    },
                    {
                      "$eq": [
                        {
                          "$len": {
                            "$ref": "bindings.referenceImages"
                          }
                        },
                        0
                      ]
                    },
                    {
                      "$eq": [
                        {
                          "$len": {
                            "$ref": "request.videos"
                          }
                        },
                        0
                      ]
                    },
                    {
                      "$eq": [
                        {
                          "$len": {
                            "$ref": "request.audios"
                          }
                        },
                        0
                      ]
                    }
                  ]
                },
                "else": true
              }
            },
            "message": "MAGI-2 / 2.5 · 首尾帧图生视频需要恰好 1 张首帧、可选 1 张尾帧，且不得传入参考图、参考视频或参考音频。"
          },
          {
            "assert": {
              "$if": {
                "condition": {
                  "$eq": [
                    {
                      "$ref": "bindings.mode"
                    },
                    "reference_to_video"
                  ]
                },
                "then": {
                  "$and": [
                    {
                      "$eq": [
                        {
                          "$len": {
                            "$ref": "bindings.lastFrameImages"
                          }
                        },
                        0
                      ]
                    },
                    {
                      "$gt": [
                        {
                          "$add": [
                            {
                              "$len": {
                                "$ref": "bindings.referenceImageURLs"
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
                        0
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$len": {
                            "$ref": "bindings.referenceImageURLs"
                          }
                        },
                        {
                          "$ref": "bindings.maxImages"
                        }
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$len": {
                            "$ref": "request.videos"
                          }
                        },
                        {
                          "$ref": "bindings.maxVideos"
                        }
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$len": {
                            "$ref": "request.audios"
                          }
                        },
                        {
                          "$ref": "bindings.maxAudios"
                        }
                      ]
                    }
                  ]
                },
                "else": true
              }
            },
            "message": "MAGI-2 / 2.5 · 多模态参考模式至少提供一组图片/视频/音频，不得传尾帧；上限 magi-2 为 10/5/5，magi-2.5 为 50/10/10。"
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
            "video_generation_mode": {
              "$ref": "bindings.mode"
            },
            "prompt": {
              "$ref": "request.prompt"
            },
            "duration": {
              "$omitEmpty": {
                "$ref": "bindings.safeDuration"
              }
            },
            "aspect_ratio": {
              "$omitEmpty": {
                "$ref": "bindings.safeAspectRatio"
              }
            },
            "resolution": "1080p",
            "generate_audio": {
              "$omitEmpty": {
                "$coalesce": [
                  {
                    "$ref": "request.providerOptions.toapis-magi-video.generate_audio"
                  },
                  {
                    "$if": {
                      "condition": {
                        "$eq": [
                          {
                            "$ref": "request.output.generateAudio"
                          },
                          true
                        ]
                      },
                      "then": true,
                      "else": null
                    }
                  }
                ]
              }
            },
            "seed": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.toapis-magi-video.seed"
              }
            },
            "image_urls": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$eq": [
                      {
                        "$ref": "bindings.mode"
                      },
                      "first_frame_image_to_video"
                    ]
                  },
                  "then": {
                    "$if": {
                      "condition": {
                        "$ref": "bindings.firstFrameURL"
                      },
                      "then": [
                        {
                          "$ref": "bindings.firstFrameURL"
                        }
                      ],
                      "else": null
                    }
                  },
                  "else": {
                    "$if": {
                      "condition": {
                        "$eq": [
                          {
                            "$ref": "bindings.mode"
                          },
                          "reference_to_video"
                        ]
                      },
                      "then": {
                        "$ref": "bindings.referenceImageURLs"
                      },
                      "else": null
                    }
                  }
                }
              }
            },
            "last_frame_url": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$eq": [
                      {
                        "$ref": "bindings.mode"
                      },
                      "first_frame_image_to_video"
                    ]
                  },
                  "then": {
                    "$ref": "bindings.lastFrameURL"
                  },
                  "else": null
                }
              }
            },
            "video_urls": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$eq": [
                      {
                        "$ref": "bindings.mode"
                      },
                      "reference_to_video"
                    ]
                  },
                  "then": {
                    "$ref": "bindings.videoURLs"
                  },
                  "else": null
                }
              }
            },
            "audio_urls": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$eq": [
                      {
                        "$ref": "bindings.mode"
                      },
                      "reference_to_video"
                    ]
                  },
                  "then": {
                    "$ref": "bindings.audioURLs"
                  },
                  "else": null
                }
              }
            },
            "client_business_id": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.toapis-magi-video.client_business_id"
              }
            },
            "webhook": {
              "$omitEmpty": {
                "$coalesce": [
                  {
                    "$ref": "request.providerOptions.toapis-magi-video.webhook"
                  },
                  {
                    "$ref": "request.providerOptions.toapis-magi-video.callback_url"
                  }
                ]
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
