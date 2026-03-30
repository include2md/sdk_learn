# Go SDK 設計說明（NATS / JetStream / Microservices）

> 目的：提供一份可交給 Codex/工程團隊實作的 SDK 設計草案。  
> 背景：系統使用 Go，內部以 Core NATS 與 JetStream 建構 event-driven / async workflow；對外需要提供簡單、穩定、可管理的 SDK。

---

## 1. 設計目標

此 SDK 的核心目標不是把 NATS client 直接暴露給使用者，而是：

1. **對外提供產品化的 Client API**，讓使用者不需要理解背後的 NATS / JetStream / 多個 microservices。
2. **對內提供一致的 messaging abstraction**，讓 command handler、core service、adapter layer 都用同一套方式傳遞 command / query / event。
3. **用 contracts 作為跨服務協議**，讓多個微服務不是靠 repo 綁在一起，而是靠共享 message contract 串接。
4. **把 public API 與 internal infra 隔離**，確保未來內部流程可調整，但不影響外部使用者。
5. **支援同步與非同步兩種操作模式**，並提供 operation status / wait / subscribe 等能力。

---

## 2. 核心觀念

### 2.1 SDK 不是 Handler，也不是 Adapter

SDK 應該被視為：

- 外部使用者的 **Client SDK**
- 內部微服務開發者的 **Messaging Toolkit**

但下列元件**不屬於 SDK 本身**：

- Command Handler
- Adapter Layer
- Core Service 的業務邏輯
- 外部服務整合邏輯

它們是**微服務實作**，只是會使用 SDK 提供的 internal bus 與 contract 來互通。

### 2.2 Public 與 Internal 要明確分離

SDK 必須明確分成兩類介面：

#### Public API（給外部使用者）
- `client.Orders.Create(...)`
- `client.Orders.CreateAsync(...)`
- `client.Operations.Get(...)`
- `client.Operations.Wait(...)`
- `client.Events.SubscribeOrderCompleted(...)`

#### Internal API（給內部微服務）
- `bus.SendCommand(...)`
- `bus.SendQuery(...)`
- `bus.PublishEvent(...)`
- `bus.HandleCommand(...)`
- `bus.HandleQuery(...)`
- `bus.SubscribeEvent(...)`

### 2.3 成功不是只有一種

在 event-driven 系統中，成功至少有兩層：

1. **Accepted**：系統已接受請求並開始處理
2. **Completed / Failed**：整個跨服務流程最終完成或失敗

因此 public SDK 不應只提供單純的 `bool success`，而應支援：

- 同步 response
- 非同步 operation id
- operation status 查詢
- wait / subscribe

---

## 3. 整體架構

```text
外部使用者
   |
   v
Public SDK Client
   |
   v
SDK Internal Bus / Transport Abstraction
   |
   +--> Core NATS (request-reply for command/query)
   |
   +--> JetStream (durable events / async workflow)
   |
   +--> Internal Services
         - command handler service
         - core service
         - adapter service
         - operation status service
```

### 3.1 建議的通訊責任

- **Core NATS**：適合 command / query 的 request-reply
- **JetStream**：適合 event persistence、async workflow、重播、consumer 管理

### 3.2 微服務責任

#### Command Service / Core Service
- 接收 command
- 做 validation / domain logic
- 發布 domain / integration event

#### Adapter Service
- 訂閱 integration event
- 呼叫外部服務
- 發布 completed / failed event

#### Operation Service（建議）
- 維護 async operation state
- 提供 status 查詢與 wait 支援

---

## 4. 建議 package 結構

```text
company-sdk/
  go.mod

  client/
    client.go
    orders.go
    payments.go
    operations.go
    events.go

  contracts/
    common/
      metadata.go
      errors.go
      operation.go

    public/
      order/
        requests.go
        responses.go
        events.go
      payment/
        requests.go
        responses.go
        events.go

  errors/
    errors.go

  internal/
    bus/
      bus.go
      command.go
      query.go
      event.go
    transport/
      nats.go
      jetstream.go
    envelope/
      envelope.go
    subject/
      naming.go
    middleware/
      logging.go
      tracing.go
      retry.go
      idempotency.go
    operation/
      tracker.go
```

### 4.1 對外開放

外部使用者應只使用：

- `client/`
- `contracts/public/`
- `contracts/common/`
- `errors/`

### 4.2 對外不開放

外部使用者不應直接使用：

- `internal/bus`
- `internal/transport`
- `internal/subject`
- `internal/envelope`

> 建議使用 Go `internal/` 機制，避免外部 module import。

---

## 5. SDK 使用者模型

SDK 實際上有兩種使用者：

### 5.1 外部使用者（客戶 / 整合者）

只關心：

- 建立 client
- 呼叫業務功能
- 查詢 operation 狀態
- 訂閱 public events

### 5.2 內部微服務開發者

只關心：

- 註冊 command/query handler
- 發布 event
- 訂閱 event
- 使用 correlation / retry / idempotency / tracing middleware

---

## 6. Public SDK API 設計

### 6.1 Client 入口

```go
package client

type Config struct {
    Endpoint string
    APIKey   string
    TenantID string
    Timeout  time.Duration
}

type Client struct {
    Orders     *OrdersClient
    Payments   *PaymentsClient
    Operations *OperationsClient
    Events     *EventsClient
}

func New(cfg Config) (*Client, error)
```

### 6.2 同步操作範例

```go
resp, err := client.Orders.Get(ctx, order.GetRequest{
    OrderID: "o-123",
})
```

### 6.3 非同步操作範例

```go
op, err := client.Orders.CreateAsync(ctx, order.CreateRequest{
    OrderID: "o-123",
    UserID:  "u-1",
    Amount:  1000,
})
```

回傳：

```go
type AcceptedOperation struct {
    OperationID   string    `json:"operation_id"`
    Status        string    `json:"status"` // accepted
    CorrelationID string    `json:"correlation_id"`
    AcceptedAt    time.Time `json:"accepted_at"`
}
```

### 6.4 Operation 查詢與等待

```go
status, err := client.Operations.Get(ctx, op.OperationID)
result, err := client.Operations.Wait(ctx, op.OperationID)
```

建議型別：

```go
type OperationStatus struct {
    ID            string         `json:"id"`
    Status        string         `json:"status"` // accepted|running|completed|failed
    CorrelationID string         `json:"correlation_id"`
    StartedAt     time.Time      `json:"started_at"`
    UpdatedAt     time.Time      `json:"updated_at"`
    CompletedAt   *time.Time     `json:"completed_at,omitempty"`
    Result        map[string]any `json:"result,omitempty"`
    ErrorCode     string         `json:"error_code,omitempty"`
    ErrorMessage  string         `json:"error_message,omitempty"`
}
```

### 6.5 Event 訂閱（只開 public events）

```go
sub, err := client.Events.SubscribeOrderCompleted(ctx, func(evt order.CompletedEvent) error {
    // handle callback
    return nil
})
```

> 注意：只建議暴露「產品化後的 public events」，不要把所有 internal workflow events 直接公開。

---

## 7. Internal Messaging API 設計

### 7.1 Bus 介面

```go
package bus

type Bus interface {
    SendCommand(ctx context.Context, subject string, cmd any, opts ...Option) (*CommandResult, error)
    SendQuery(ctx context.Context, subject string, query any, opts ...Option) (*QueryResult, error)
    PublishEvent(ctx context.Context, subject string, evt any, opts ...Option) error

    HandleCommand(subject string, handler any, opts ...Option) error
    HandleQuery(subject string, handler any, opts ...Option) error
    SubscribeEvent(subject string, handler any, opts ...Option) error

    Use(middlewares ...Middleware)
}
```

### 7.2 Bus 用途

Bus 是給**內部服務開發者**使用的工具層，不是 public SDK 入口。

例如：

#### order-service
```go
bus.HandleCommand(ordercontract.CmdCreate, handleCreateOrder)
```

#### payment-adapter
```go
bus.SubscribeEvent(ordercontract.EvtCreated, handlePayment)
```

---

## 8. Envelope 與 Metadata

建議所有 command / query / event 都統一 envelope。

```go
type Envelope[T any] struct {
    ID            string            `json:"id"`
    Type          string            `json:"type"`
    Kind          string            `json:"kind"` // command|query|event
    Source        string            `json:"source"`
    Subject       string            `json:"subject"`
    CorrelationID string            `json:"correlation_id,omitempty"`
    CausationID   string            `json:"causation_id,omitempty"`
    TraceID       string            `json:"trace_id,omitempty"`
    SchemaVersion string            `json:"schema_version"`
    OccurredAt    time.Time         `json:"occurred_at"`
    Headers       map[string]string `json:"headers,omitempty"`
    Data          T                 `json:"data"`
}
```

### 8.1 必要 metadata

- `id`
- `type`
- `kind`
- `correlation_id`
- `causation_id`
- `trace_id`
- `schema_version`
- `occurred_at`

這些欄位用於：

- 跨服務追蹤
- 操作關聯
- replay / dedupe / debug
- schema migration

---

## 9. Subject 命名建議

不要讓使用者自己拼 subject string。

建議透過 helper 或 contract 常數管理，例如：

```go
const (
    CmdOrderCreate                     = "cmd.order.create"
    QryOrderGet                        = "qry.order.get"
    EvtOrderCreated                    = "evt.order.created"
    EvtIntegrationPaymentRequested     = "evt.integration.payment.authorize.requested"
    EvtIntegrationPaymentCompleted     = "evt.integration.payment.authorize.completed"
    EvtIntegrationPaymentFailed        = "evt.integration.payment.authorize.failed"
)
```

原則：

- `cmd.*`：command
- `qry.*`：query
- `evt.*`：event
- `evt.integration.*`：跨 bounded context / adapter integration event
- `evt.workflow.*`：流程狀態事件（建議 internal only）

---

## 10. Command / Query / Event 的語意區分

### 10.1 Command
表示「請做某件事」。

特性：
- 通常是 request-reply
- 通常只有一個主要 handler
- 適合走 Core NATS

### 10.2 Query
表示「請回我資料」。

特性：
- 必須有 response
- 適合 request-reply
- 適合走 Core NATS

### 10.3 Event
表示「某件事已發生」。

特性：
- 可多方訂閱
- 適合 durable / replay
- 適合走 JetStream

---

## 11. 微服務與 SDK 的關係

### 11.1 正確理解

SDK 提供的是：
- 發送與接收訊息的工具
- 對外產品化 client
- 共用 contract / metadata / middleware

微服務負責的是：
- command handler
- adapter logic
- core business logic
- external API integration

### 11.2 關係圖

```text
外部使用者 --(client)--> SDK public API
                              |
                              v
                        SDK internal bus
                              |
             +----------------+----------------+
             |                                 |
             v                                 v
      order-service                      payment-adapter
   (command handler)                     (adapter layer)
```

> Adapter layer 不是 SDK 的一部分。SDK 只是提供 `SubscribeEvent(...)` 讓 adapter 容易實作。

---

## 12. 回答兩個核心問題

### 12.1 使用者如何知道「成功」？

建議設計：

#### 同步操作
直接回 response：

```go
resp, err := client.Users.Get(ctx, req)
```

#### 非同步操作
先回 accepted，再讓使用者查詢 / 等待：

```go
op, err := client.Orders.CreateAsync(ctx, req)
status, err := client.Operations.Get(ctx, op.OperationID)
final, err := client.Operations.Wait(ctx, op.OperationID)
```

也就是把成功拆成：

- `accepted`
- `completed`
- `failed`

### 12.2 使用者可以透過 SDK 取得 Core NATS / JetStream 行為嗎？

#### 可以暴露的層級
- operation status
- timeout / retry 結果
- public event subscription
- delivery / processing 狀態資訊

#### 不建議直接暴露的層級
- raw `nats.Conn`
- raw `jetstream.Context`
- raw stream / consumer / ack policy
- raw subject publish

原則：

> 暴露「產品化後的能力」，不要暴露「底層 broker 細節」。

---

## 13. Middleware 與 Cross-Cutting Concerns

建議 Bus 支援 middleware chain。

```go
type Middleware func(HandlerFunc) HandlerFunc
```

建議內建：

- Logging
- Tracing
- Recovery
- Retry classification
- Idempotency
- Metrics
- Correlation propagation

### 13.1 Idempotency

JetStream 可以用 `Nats-Msg-Id` 協助去重，但應用層仍需要自己的 idempotency 設計。

建議抽象：

```go
type IdempotencyStore interface {
    Seen(ctx context.Context, key string) (bool, error)
    Mark(ctx context.Context, key string, ttl time.Duration) error
}
```

---

## 14. Errors 設計

外部 SDK 應提供穩定錯誤模型，不要直接把 raw broker error 暴露出去。

建議：

```go
var (
    ErrUnauthorized = errors.New("unauthorized")
    ErrTimeout      = errors.New("timeout")
    ErrConflict     = errors.New("conflict")
    ErrNotFound     = errors.New("not_found")
    ErrFailed       = errors.New("operation_failed")
)
```

並支援 typed error：

```go
type SDKError struct {
    Code       string
    Message    string
    Retryable  bool
    OperationID string
}
```

---

## 15. Contracts 管理策略

### 15.1 為什麼 contracts 要跟 SDK 分層？

因為：
- SDK 是工具能力
- Contracts 是協議

雖然可以在同一個 repo 內，但不應混成同一層。

### 15.2 建議目錄

```text
contracts/
  common/
  public/
    order/
    payment/
  internal/
    workflow/
    adapter/
```

### 15.3 public / internal 分離

- `public/`：對外承諾，慎重版控
- `internal/`：內部流程使用，不對外保證穩定性

---

## 16. 非 Monorepo 建議

如果未來不是 monorepo，建議至少拆成：

- `company-sdk`
- `company-contracts`
- 各 microservice repo

但如果當前希望外部只安裝一個 repo，也可先做成單 repo、多層 package：

```text
company-sdk/
  client/
  contracts/
  internal/
```

之後仍保有拆分空間。

---

## 17. 典型使用流程

### 17.1 外部使用者

```go
import (
    sdk "github.com/yourorg/company-sdk/client"
    "github.com/yourorg/company-sdk/contracts/public/order"
)

func main() {
    client, err := sdk.New(sdk.Config{
        Endpoint: "nats://api.company.internal:4222",
        APIKey:   "xxx",
        TenantID: "tenant-a",
    })
    if err != nil {
        panic(err)
    }

    op, err := client.Orders.CreateAsync(context.Background(), order.CreateRequest{
        OrderID: "o-123",
        UserID:  "u-1",
        Amount:  1000,
    })
    if err != nil {
        panic(err)
    }

    result, err := client.Operations.Wait(context.Background(), op.OperationID)
    if err != nil {
        panic(err)
    }

    fmt.Printf("final status: %s\n", result.Status)
}
```

### 17.2 內部 order-service

```go
func Register(bus bus.Bus) error {
    return bus.HandleCommand(ordercontract.CmdCreate, handleCreateOrder)
}

func handleCreateOrder(ctx context.Context, cmd ordercontract.CreateCommand) (*bus.CommandResult, error) {
    // validation
    // write DB
    // publish evt.order.created
    return &bus.CommandResult{Status: "accepted"}, nil
}
```

### 17.3 內部 payment-adapter

```go
func Register(bus bus.Bus) error {
    return bus.SubscribeEvent(ordercontract.EvtCreated, handlePayment)
}

func handlePayment(ctx context.Context, evt ordercontract.CreatedEvent) error {
    // call external payment API
    // publish evt.integration.payment.authorize.completed
    return nil
}
```

---

## 18. 不建議做的事

### 18.1 不要讓外部使用者直接操作 Bus

```go
// 不建議
bus.SendCommand(...)
js.Publish(...)
```

### 18.2 不要讓外部自己組 subject

```go
// 不建議
client.RawPublish("evt.order.created", payload)
```

### 18.3 不要把 internal workflow event 全部公開

否則會造成：
- 外部依賴內部流程
- 不敢調整內部架構
- 版本管理困難

### 18.4 不要把 handler / adapter 寫進 SDK

SDK 應提供工具，不應承擔具體業務流程。

---

## 19. MVP 實作建議

第一版建議先做：

1. `client.New(...)`
2. `client.<Domain>.CreateAsync(...)`
3. `client.Operations.Get(...)`
4. `client.Operations.Wait(...)`
5. `internal/bus` with:
   - `SendCommand`
   - `PublishEvent`
   - `HandleCommand`
   - `SubscribeEvent`
6. 基本 Envelope 與 Metadata
7. Logging / Tracing / Recovery middleware
8. 統一 errors

先不要做過大的功能：
- raw broker API 暴露
- 過度泛化的 workflow DSL
- 把所有 internal event 都對外公開

---

## 20. 給 Codex 的實作提示

可優先產出的檔案：

```text
client/client.go
client/orders.go
client/operations.go
contracts/common/operation.go
contracts/public/order/requests.go
contracts/public/order/responses.go
internal/bus/bus.go
internal/envelope/envelope.go
internal/transport/nats.go
internal/transport/jetstream.go
errors/errors.go
```

### 建議優先定義的型別

- `client.Config`
- `client.Client`
- `AcceptedOperation`
- `OperationStatus`
- `Envelope[T]`
- `Bus`
- `CommandResult`
- `SDKError`

### 建議先 mock transport

第一階段可先用 interface + fake transport，避免一開始直接綁死 NATS 連線細節：

```go
type CommandTransport interface {
    Request(ctx context.Context, subject string, payload []byte) ([]byte, error)
}

type EventTransport interface {
    Publish(ctx context.Context, subject string, payload []byte, headers map[string]string) error
    Subscribe(subject string, handler func([]byte) error) error
}
```

後續再接：
- Core NATS request-reply
- JetStream durable consumer

---

## 21. 最終結論

這份設計的核心原則如下：

1. **外部使用者只用 public client，不碰 internal bus。**
2. **SDK 提供工具，不提供業務 handler / adapter。**
3. **多個微服務靠 contracts 串接，不靠 repo 結構串接。**
4. **外部成功狀態要分 accepted 與 completed/failed。**
5. **暴露產品化能力，不暴露 raw NATS / JetStream 細節。**
6. **SDK 與 contracts 可以放在同一專案，但必須分層。**

如果要一句話總結：

> 這個 SDK 應該是「對外的產品化入口 + 對內的一致 messaging toolkit」，而不是「把 NATS / JetStream 原樣包裝後丟給使用者」。
