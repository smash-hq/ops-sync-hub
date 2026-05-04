# ops-sync-hub

## 1. 概述

* **服务名称**：初步定义为 `ops-sync-hub`
* **接口用途**：接收 SDK 回调数据，用于 **渠道推广统计、广告追踪、参数安装** 等场景。
* **调用方**：SDK 客户端(Android / iOS / HarmonyOS / Web 等)

---

## 2. 接口信息

* **请求方式**：`POST`
* **请求地址**：
  ```
  https://<domain>/api/sdk/callback
  ```
* **请求类型**：`application/json`