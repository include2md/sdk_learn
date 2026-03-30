# Go SDK 使用與治理說明（Public / Internal / 擴展 / 版本）

> 本文件是 `doc/go-sdk-design-spec.md` 的實務補充，目標是說明「如何使用、如何理解、如何長期擴展與管理」，不改變既有設計原則。

---

## 1. 核心定位與讀法

這個 SDK 同時有兩個定位：

1. Public SDK（對外）：給外部服務、整合者、產品調用端使用。
2. Internal Toolkit（對內）：給微服務開發者使用的一致 messaging abstraction。

請把它理解為兩層：

- 上層是產品化 API（`client/*`），面向業務語意。
- 下層是消息與傳輸工具（`internal/*`），面向服務協作。

關鍵原則：

- 外部用戶不應直接依賴 broker 細節。
- 內部服務透過 contracts 協作，不透過 repo 結構耦合。
- 非同步成功分兩段：`accepted` 與 `completed/failed`。

---

## 2. 快速開始（Public SDK）

### 2.1 啟動依賴

```bash
docker compose -f deploy/docker-compose.yml up -d
export MONGO_URI=mongodb://127.0.0.1:27017
```

### 2.2 啟動內部 worker（示範內部處理流程）

```bash
go run ./cmd/inbox-worker
```

### 2.3 在外部服務中呼叫 SDK

```go
package main

import (
    "context"
    "fmt"
    "os"
    "time"

    "sdk_learn/client"
    inbox "sdk_learn/contracts/public/inbox"
)

func main() {
    ctx := context.Background()

    cli, err := client.New(client.Config{
        NATSURL:          "nats://127.0.0.1:4222",
        MongoURI:         os.Getenv("MONGO_URI"),
        MongoDatabase:    "sdk_learn_it",
        RequestTimeout:   5 * time.Second,
        WaitPollInterval: 100 * time.Millisecond,
    })
    if err != nil {
        panic(err)
    }
    defer cli.Close()

    accepted, err := cli.Inbox.SendMessageAsync(ctx, inbox.SendMessageRequest{
        MessageID: "m-1001",
        Sender:    "sender@test.com",
        Recipient: "recipient@test.com",
        Subject:   "hello",
        Body:      "world",
    })
    if err != nil {
        panic(err)
    }

    final, err := cli.Operations.Wait(ctx, accepted.OperationID)
    if err != nil {
        panic(err)
    }

    msg, err := cli.Inbox.GetMessage(ctx, inbox.GetMessageRequest{MessageID: "m-1001"})
    if err != nil {
        panic(err)
    }

    fmt.Printf("accepted=%s final=%s message=%s\n", accepted.Status, final.Status, msg.Status)
}
```

### 2.4 成功語意（必讀）

- `SendMessageAsync` 回傳 `accepted`：代表系統已接收請求。
- `Operations.Get/Wait` 才代表流程最終結果（`completed` 或 `failed`）。
- `Inbox.GetMessage` 用來讀訊息狀態與內容。

---

## 3. Internal（微服務端）怎麼用

內部服務不是呼叫 public API，而是註冊 handler 與處理事件。

目前範例在 `cmd/inbox-worker/worker.go`，流程是：

1. 收到 `cmd.inbox.send`（command）。
2. 寫入 operation/message 初始狀態（MongoDB）。
3. 發 `evt.inbox.accepted`（JetStream）。
4. 完成投遞後更新最終狀態。
5. 發 `evt.inbox.delivered` 或 `evt.inbox.failed`。

這種模式可直接複製到未來的新服務：

- `billing-worker`、`notification-worker`、`audit-service` 都可共用同一套 bus + contracts。

---

## 4. Public 與 Internal 的邊界

### 4.1 Public（對外）

外部服務只應依賴：

- `client/*`
- `contracts/public/*`
- `contracts/common/*`
- `errors/*`

外部服務不應依賴：

- `internal/*`
- raw NATS / JetStream API
- subject string 的內部命名細節

### 4.2 Internal（對內）

內部服務應依賴：

- `internal/bus/*`
- `internal/transport/*`
- `contracts/internal/*`（內部協議）
- `internal/subject/*`

內部服務不應對外承諾 internal event shape；對外契約必須在 `contracts/public/*`。

---

## 5. 設計理念（為何這樣做）

### 5.1 產品化 API vs 基礎設施 API

對外暴露的是「業務能力」，不是「broker 功能」。

- 好處：外部整合者不需要學 NATS/JetStream。
- 好處：未來可替換傳輸細節而不破壞外部程式。

### 5.2 非同步成功分層

在 event-driven 架構，`accepted` 不等於 `completed`。

- 好處：語意正確，避免誤判成功。
- 好處：可清楚做超時、補償、重試與觀測。

### 5.3 contracts 驅動而不是 repo 驅動

微服務以共享契約溝通，而不是彼此 import 實作。

- 好處：跨 repo / 多團隊協作時界線清晰。
- 好處：降低服務間編譯耦合與發布耦合。

### 5.4 可演進性優先

把 public/internal 分層，可讓內部流程自由演進，外部仍穩定。

- 內部可改：subject 細節、stream/consumer 調參、handler 拆分。
- 外部穩定：method 名稱、request/response shape、錯誤模型。

---

## 6. 未來擴展策略（更多微服務與外部整合）

### 6.1 增加新 Domain 的標準步驟

以 `Inbox` 為模板，新增例如 `Payments`：

1. 加 `contracts/public/payments`。
2. 加 `contracts/internal/payments`。
3. 加 `client/payments.go`（public façade）。
4. 加 `internal/subject/payments.go`（subject 常數）。
5. 新增對應 worker/service 註冊 command/event handler。
6. 加 domain 的整合測試。

### 6.2 增加更多內部微服務

當微服務變多（例如 notification、audit、fraud、billing），建議：

1. 以 `evt.integration.*` 區分跨 bounded context 事件。
2. 每個服務只訂閱自己需要的事件，避免全量耦合。
3. 使用 correlation/trace ID 串起跨服務追蹤。
4. 所有狀態落到可查詢存儲（如 operation store）支援查詢與等待。

### 6.3 增加更多外部服務調用 SDK

當外部服務增多（BFF、Partner API、Batch job、Admin console），建議：

1. 統一只走 public SDK，不直接碰 broker。
2. 封裝統一初始化（config、timeout、auth、tenant metadata）。
3. 以同一錯誤語意（`ErrTimeout`、`ErrNotFound`、`SDKError`）做重試與告警分類。
4. 對外文件固定提供「accepted / completed」的狀態機示意。

---

## 7. SDK 對外介紹建議（文件與教育）

對外介紹請固定用以下結構，降低誤用：

1. 你會得到什麼：穩定的業務 API，不需要理解 broker。
2. 一個最短範例：`SendMessageAsync -> Wait -> GetMessage`。
3. 狀態語意：accepted 與 completed/failed 的差異。
4. 錯誤處理：timeout、not_found、operation_failed。
5. 相容性與版本：哪些是穩定承諾（public contracts）。
6. 升級指南：每個 major/minor 的變更摘要與遷移範例。

---

## 8. 版本管理策略（SDK 與 Contracts）

### 8.1 建議語義化版本（SemVer）

- MAJOR：破壞性變更（public API 或 public contract 破壞相容）。
- MINOR：向後相容新增（新欄位、新 API、新 domain）。
- PATCH：修正 bug，不改外部語意。

### 8.2 Go module 版本建議

- `v1`：`module your/sdk`
- `v2+`：`module your/sdk/v2`（Go 官方做法）

### 8.3 Public Contract 演進規範

允許（通常不破壞）：

- 新增 optional 欄位。
- 新增新的 API method。

需升 major（通常破壞）：

- 刪除欄位。
- 改欄位語意或型別。
- 改 method 簽名。
- 改既有錯誤代碼語意。

### 8.4 Internal Contract 演進規範

`contracts/internal/*` 可較快演進，但建議仍做以下治理：

1. 明確標記 owner service。
2. 保留變更紀錄與 deprecation 期。
3. 以整合測試防止跨服務回歸。

### 8.5 發版與升級流程建議

1. 每次發版產生 changelog。
2. 每次 MINOR/MAJOR 提供 migration guide。
3. 每次 MAJOR 提供至少一版過渡期（雙寫、雙讀或 adapter）。
4. 重要升級提供對照範例（舊寫法 vs 新寫法）。

---

## 9. 長期治理與管理建議

### 9.1 Repository 治理

- `contracts/public` 視為對外承諾層，變更需高標準 review。
- `internal/*` 允許演進，但需維持測試與觀測一致性。
- `doc/` 保持 onboarding 可讀，避免只靠口頭傳承。

### 9.2 測試治理

至少分三層：

1. Unit tests：client、bus、repository 行為。
2. Integration tests：compose + worker + sdk 全鏈路。
3. Contract tests：跨服務契約相容性檢查（建議補上）。

### 9.3 觀測與追蹤

建議逐步補齊：

1. 統一 correlation ID。
2. tracing middleware。
3. event publish / handle metrics。
4. operation SLA（accepted 到 completed 延遲）。

### 9.4 多團隊協作

當服務數量增長，建議建立：

1. Contract owner 名單。
2. 發版節奏與破壞性變更審核機制。
3. SDK 使用規範（public only、禁止 raw broker）。

---

## 10. 常見誤解與正確作法

誤解：`SendMessageAsync` 成功就代表投遞成功。  
正確：它只代表已接受，最終要看 `Operations.Wait/Get`。

誤解：外部服務可直接 publish internal event。  
正確：外部只能用 public client，internal event 不是外部契約。

誤解：internal subject 只是字串，改名無所謂。  
正確：subject 屬於 internal contract，仍需變更治理與相容策略。

誤解：只有 SDK 版本要管，contracts 不重要。  
正確：contracts 才是跨服務協作核心，應與 SDK 一起版本治理。

---

## 11. 實作對照（本 repo）

- Public API
  - `client/client.go`
  - `client/inbox.go`
  - `client/operations.go`
- Internal usage example
  - `cmd/inbox-worker/main.go`
  - `cmd/inbox-worker/worker.go`
- Contracts
  - `contracts/common/*`
  - `contracts/public/inbox/*`
  - `contracts/internal/inbox/*`
- Infra abstraction
  - `internal/bus/*`
  - `internal/transport/*`
  - `internal/repository/*`

---

## 12. 建議下一步

1. 補上 public API 的錯誤碼表（文件化 retryable/non-retryable）。
2. 補上 SDK 升級指南模板（`docs/upgrade-guides/*`）。
3. 為每個新增 domain 建立一致的 checklist（contract、client、worker、integration test、changelog）。
4. 導入 contract compatibility check（CI gate）。

