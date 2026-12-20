# 設計

ASU Editor 由 Go 啟動本機 HTTP 伺服器。Windows 同 Linux 先嘗試 Chromium 系列 App 視窗，之後使用系統預設瀏覽器。瀏覽器負責 Markdown 編輯、預覽同草稿，Go 負責本機文件、工作區同編碼轉換。`go:embed` 將 `public/` 打包入執行檔，發行版可以直接啟動。

```mermaid
flowchart LR
    CLI[Go 啟動入口] --> HTTP[本機 HTTP 伺服器]
    HTTP --> WEB[靜態資產]
    HTTP --> API[文件及工作區 API]
    WEB --> UI[瀏覽器編輯器]
    UI --> API
    UI --> DRAFT[瀏覽器草稿及偏好]
    UI --> FRAME[Archyne 沙箱圖形畫布]
    API --> DISK[本機文件與設定]
```

## 模組

| 模組 | 職責 |
| --- | --- |
| [`cmd/asu-editor/`](../cmd/asu-editor/main.go) | 讀取啟動參數、監聽 `127.0.0.1`、開啟瀏覽器、執行單次提權存檔。 |
| [`desktop_windows.go`](../cmd/asu-editor/desktop_windows.go)、[`desktop_linux.go`](../cmd/asu-editor/desktop_linux.go) | 偵測 Chromium 系列瀏覽器並用 `--app` 啟動。 |
| [`assets.go`](../assets.go)、[`internal/web/`](../internal/web/handler.go) | 嵌入 `public/`、提供 MIME、CSP、Archyne 靜態資產 CORS 同 gzip。 |
| [`internal/documents/`](../internal/documents/handler.go) | 文件 API、路徑授權、原生選檔、存檔、工作區及最近文件。Windows 同 Linux 分別有平台實作。 |
| [`internal/textencoding/`](../internal/textencoding/encoding.go) | 將外部編碼解碼成編輯器用嘅 UTF-8 文字，並按指定編碼輸出。 |
| [`public/index.html`](../public/index.html)、[`public/editor.js`](../public/editor.js) | 編輯器殼層、選單、文件分頁、草稿生命週期、快捷鍵及 API 串接。 |
| [`public/workspace.js`](../public/workspace.js)、[`public/command-palette.js`](../public/command-palette.js)、[`public/editor-display.js`](../public/editor-display.js) | 工作區側欄同右鍵選單、命令面板及 Quick Open、字體同縮放。 |
| [`public/ui/markdown-editor.js`](../public/ui/markdown-editor.js)、[`public/ui/task-diagrams.js`](../public/ui/task-diagrams.js) | Cherry Markdown 同 CodeMirror 組裝、標題大綱解析、Mermaid 預覽同 Archyne 畫布。 |
| [`tools/source-editor/`](../tools/source-editor/entry.mjs) | 原始碼語法擴充。獨立 CodeMirror bundle 喺首次開啟非 Markdown 文件時載入。 |
| [`public/macros.js`](../public/macros.js)、[`public/text-tools.js`](../public/text-tools.js) | 錄製文件編輯步驟、重播同文字工具。重播先喺獨立編輯狀態計算，成功後用一次交易寫返目前文件。 |

## 文件、工作區同狀態

文件由系統選檔視窗、工作區或最近清單交俾 Go 開啟。前端以 `grant` 引用本機檔案，以 `revision` 記住讀取嗰刻嘅版本。儲存前會再檢查版本，遇到外部修改會拒絕覆寫，可以重新載入或者另存新檔。普通存檔先寫同目錄暫存檔，再替換目標文件。提權存檔由系統授權後執行單次寫入。文件及編解碼路徑設有 16 MiB 上限。

| 資料 | 位置 | 內容 |
| --- | --- | --- |
| 開啟嘅分頁、草稿、偏好 | 目前網址嘅瀏覽器 `localStorage` | `asu-editor:documents` 存文件內容同分頁。`asu-editor:outline`、`asu-editor:theme`、`asu-editor:display`、`asu-editor:workspace` 存介面偏好。轉端口會換瀏覽器儲存範圍。 |
| 工作區 | `~/.config/asu-editor/workspaces.json` | `workspaces` 陣列，每個工作區以 `id` 識別，另有 `name`、`paths` 同可選嘅 `excluded`。`excluded` 記住從已加入資料夾移除嘅子項目。 |
| 最近文件 | `~/.config/asu-editor/recently` | 純文字，最多 50 筆，每行一個絕對路徑，可以加 `:行號`，行號由 1 開始。 |
| 磁碟草稿 | `~/.config/asu-editor/cache/` | `index.json` 指向現行草稿快照。暫存內容採用所選行尾同可完整往返嘅編碼。更新時核對版本，避免同時寫入互相覆蓋。 |
| 文件授權金鑰 | Go `os.UserConfigDir()` 下嘅 `ASU Editor/file-grants.key` | 用於驗證文件授權。Windows 一般喺 `%AppData%`，Linux 一般喺 `$XDG_CONFIG_HOME` 或 `~/.config`。 |

工作區嘅 `paths` 係指向磁碟項目嘅參照，同一份資料可以出現喺多個工作區。加入、移動、移除同刪除工作區改動嘅係成員關係。磁碟改名會同步更新其他工作區及最近文件嘅參照。磁碟刪除會先經介面確認，Go 會先移到同目錄暫存位置，寫好工作區設定後再清理。工作區及最近文件嘅設定寫入共用檔案鎖，並經暫存檔替換。

## 本機 HTTP API

前端向同源嘅 `/api/<route>` 發請求。`requestAPI()` 冇 body 時用 `GET`，有 body 時用 `POST`。設 `json=true` 會序列化 body 並加 `Content-Type: application/json`。所有請求都要帶 `X-ASU-Request: 1`，`Host` 要同 Go 啟動時設定嘅 host 同 port 一致。非 `GET` 請求嘅 `Origin` 必須係 `http://<host:port>`，預設係 `http://127.0.0.1:4173`。瀏覽器會自行加 `Host` 同 POST 嘅 `Origin`。API 回應帶 `Cache-Control: no-store`。程式碼見 [前端 helper](../public/editor.js) 同 [Go handler](../internal/documents/handler.go)。

| 方法及路徑 | 用途 |
| --- | --- |
| `GET /api/features` | 檢查系統選檔及提權儲存能力。 |
| `POST /api/files` | 開啟、重讀、由最近清單開啟、儲存、另存及改名。欄位見下節。 |
| `POST /api/decode?encoding=auto` | 接收文件位元組，回傳 UTF-8 Markdown 同偵測到嘅編碼。亦可指定編碼代碼。 |
| `POST /api/encode?encoding=<代碼>` | 接收 UTF-8 文字，輸出指定編碼嘅位元組。 |
| `POST /api/workspaces` | 工作區清單、成員管理、目錄瀏覽、磁碟操作。動作定義見 [`workspaces.go`](../internal/documents/workspaces.go)。 |
| `POST /api/recent` | `list` 讀最近清單、`visit` 調整最近次序、`position` 記錄行號。 |
| `POST /api/drafts` | 讀取未儲存草稿，或者以快照版本更新快取。 |
| `GET /api/fonts` | 讀取 Windows 或 Linux 本機字體家族。 |
| `POST /api/opencc` | 用內建模式調用 OpenCC 原生 CLI，回傳轉換文字。 |
| `POST /api/text-tools` | 用專用 adapter 調用 sort、diff 或 ctags。前端送入文字同固定選項，由 Go 管理暫存檔、參數同執行時限。Git HEAD 用同一入口。 |
| `GET /api/plugins` | 列出當前平台可用嘅第三方文字工具。 |
| `POST /api/plugins/run` | 以 `{id, text, option?}` 執行文字插件，成功回 `{text}`。 |
| `GET /api/plugin-commands` | 從 manifest 讀取 `asu-plugin-v1` 指令，供選單、命令面板同資料庫範本使用。 |
| `POST /api/plugin-commands/run` | 接收 `{plugin, command, input, grant?}`。經標準插件協議執行，回型別化結果 `{type, data}`，或者下載插件喺工作目錄產生嘅檔案。 |
| `POST /api/terminal/sessions` | 取得單次使用嘅 Terminal WebSocket 票證。 |
| `GET /api/terminal/profiles`、`POST /api/terminal/profiles` | 讀取設定檔及預設值，或者以 `save`、`remove`、`default` 更新本機 TOML。 |
| `GET /api/database`、`POST /api/database` | 列出連線設定、執行查詢同命令，或者選取 SQLite 檔案。 |
| `POST /api/html-preview` | 以目前 HTML 草稿建立獨立嘅本機預覽網址。 |
| `POST /api/markdown-export` | 用 `{markdown, format, name, grant?}` 匯出目前草稿。回傳 HTML、PDF 或 DOCX 檔案。授權用嚟限定本機圖片嘅根目錄。 |

JS 同 Go 以路由、JSON 欄位、HTTP 狀態碼訂明請求同回應。現有操作都可用 HTTP 狀態碼表達完成、取消同衝突，所以沿用 HTTP/JSON。Terminal 嘅連續輸入輸出有獨立嘅雙向協議。CLI 插件用版本化嘅 stdin/stdout JSON。

### 資料庫操作協議

`GET /api/database` 回傳 `[{id, kind, label}]`。`POST /api/database` 接收 `{action:"run", statement, address, kind?, database?, affected?}`，或者以 `profile` 代替直填嘅連線欄位。未指定 `kind` 時用網址 scheme 判斷。MongoDB 資料庫名稱可放喺網址路徑，亦可以用 `database` 指定。SQL 用 `affected:true` 取得影響列數。SQLite 選檔用 `{action:"choose-sqlite"}`，成功回傳 `{path}`，取消回傳 `204`。

`{action:"run-editor", source, grant?}` 解析文件頭嘅連線同輸出註釋，並執行剩餘內容。無 `@file` 時回傳 `{format, content, truncated?}`，前端以相應副檔名開新分頁。指定 `@file` 時以文件授權解析相對路徑，並用現有嘅原子存檔流程建立新檔，撞名就加本機時間及序號。回傳 `{format, path, truncated?}`。HTML 結果會開啟整頁預覽。

Go 喺現有本機 API 嘅 Host、Origin 同請求標頭檢查後，由 manifest 嘅 `driver` 或 `schemes` 揀資料庫指令，經 `asu-plugin-v1` 交畀插件。內置 adapter 依次查看 TOML 嘅 `database.clients`、原生工具 manifest 同 `PATH`。各 adapter 將 PostgreSQL CSV、MySQL XML、SQLite JSON、Redis JSON 或 MongoDB Extended JSON 整理為 `{columns, rows, text, affected, truncated}`。編輯器查詢結果由 Go 轉成 HTML、CSV、Text 或 JSON。面板用 manifest 嘅查詢範本產生 DSL。

MongoDB adapter 接收 Extended JSON 命令或者一條 `db.collection.method(...)` 操作。透過 stdin 傳入固定嘅 `mongosh` 腳本。腳本會解析指定方法同字面參數，再產生 MongoDB 命令文件。

### 比較文件協議

統一差異用 manifest 宣告嘅 `compare` 指令，以 `{baseline, text}` 取得 `{text, different}`。左右並排用 CodeMirror 處理比對同行內高亮。Git HEAD 係 `context` 指令，Go 驗證目前文件授權後畀插件讀取 Git 版本，回 `{markdown, encoding}`。逐段套用會先核對目前分頁同套用前文字，再將變更作為一筆可復原嘅編輯。

### HTML 預覽協議

`POST /api/html-preview` 接收 `{html, grant?}`，回傳 `{url}`。網址使用同一個本機監聽端口下嘅獨立 `*.asu-preview.localhost` 來源。Go 暫存目前文件內容。以 HTML 文件授權開啟嘅預覽，可以讀取該文件資料夾同子資料夾嘅 HTML、CSS、圖片同字體。瀏覽器會跟隨一般 URL 規則解析相對路徑。預覽只接收讀取請求，沙箱限制 JavaScript、表單提交同嵌入內容。

### 文件操作協議

`POST /api/files` 接收 JSON 物件，由必填嘅 `action` 決定要用邊啲欄位。

| `action` | JSON 欄位 | `200 OK` 回應 |
| --- | --- | --- |
| `open` | `encoding` 可用 `auto` 或指定編碼。Go 開系統選檔視窗，可選多個檔案。 | `{documents, failures, workspaceChanged, workspaceError?}`。每個成功開啟嘅文件放喺 `documents`，個別讀取或解碼失敗嘅訊息放喺 `failures`，全部成功時 `failures` 係 `null`。 |
| `reopen` | `grant`、`encoding`。 | 從磁碟重讀嘅文件。 |
| `openRecent` | `grant`、`encoding`。一般用最近清單回傳嘅 `grant` 同 `auto`。 | 文件，可能附帶工作區更新結果。 |
| `save` | `grant`、`revision`、`encoding`、`markdown`，可選 `elevated`。 | 寫入後嘅文件資料，含新 `revision`。 |
| `saveAs` | `name`、`encoding`、`markdown`，可選 `grant` 同 `elevated`。Go 開系統另存視窗，有效嘅舊 `grant` 只用嚟提供初始目錄。 | 新位置嘅文件資料，可能附帶工作區更新結果。 |
| `rename` | `grant`、`revision`、`name`，`encoding` 會帶返落回應。 | 同一目錄下改名後嘅文件資料，含新 `path` 同 `grant`。 |

文件物件包括 `name`、`path`、`grant`、`revision`、`encoding` 同 `markdown`。`open`、`reopen` 同 `openRecent` 回傳解碼後嘅文字。保存同改名嘅回應中 `markdown` 係空字串，前端保留自己嘅編輯內容。回應亦可能有 `lineEnding`、`workspaceChanged` 同 `workspaceError`。存檔時 `encoding` 應傳實際編碼代碼，`markdown` 係完整文字，包括要寫入嘅行尾。`elevated` 只適用於 `save` 同 `saveAs`，用之前可查 `GET /api/features`。

`grant` 係 Go 簽發嘅本機路徑憑證，前端照原樣傳返。`revision` 代表磁碟檔案嘅位元組版本。儲存或改名成功後，用回應更新呢兩個欄位。檔案同存檔文字各有 16 MiB 上限，JSON body 上限係 96 MiB。

| HTTP 狀態 | 意義 |
| --- | --- |
| `204 No Content` | 使用者取消系統選檔、另存或確認。回應冇 body。 |
| `400 Bad Request` | JSON 解碼失敗，例如格式錯誤或 body 超過解碼上限。 |
| `403 Forbidden` | `Host`、`Origin` 或 `X-ASU-Request` 核對失敗。 |
| `409 Conflict` | 磁碟版本已變更。可重新載入或另存。 |
| `422 Unprocessable Entity` | action 或欄位無效、`grant` 驗證失敗，或者操作失敗。 |
| `503 Service Unavailable` | 文件路徑授權功能不可用。 |

以上錯誤回應格式係 `{"message":"錯誤訊息"}`。`requestAPI()` 將非 2xx 回應轉做帶 `status` 嘅 JS `Error`，冇可讀訊息時用 `HTTP <status>`。`fileRequest()` 負責送出 `{action, ...fields}`、解碼成功 JSON，同埋將 `204` 轉成 `null`。`runFileOperation()` 係前端操作包裝，會先保存草稿，執行期間停用相關控制項，失敗時喺狀態欄顯示錯誤，完成後恢復控制項。原生選檔能力不可用時，前端可以用瀏覽器選檔同下載。

```js
runFileOperation(async () => {
  const result = await fileRequest('open', {encoding: 'auto'});
  if (result === null) return;
  // 處理 result.documents、result.failures 同工作區更新。
});
```

### Terminal 串流協議

1. `POST /api/terminal/sessions` 傳 `{cols, rows, grant?, profile?}`。`profile` 係已配置嘅 ID，由 Go 解析執行檔及參數。起始目錄優先用設定檔嘅絕對路徑，其次用有效文件 `grant` 嘅目錄，最後用使用者主目錄。成功回 `201` 同 `{protocol:"asu-terminal-v1",ticket}`。票證有效期 20 秒，只可用一次。顯示尺寸範圍係 2–500 欄、2–300 行。伺服器同時最多接受 12 個連線同待用票證。
2. 前端連到同源 `/api/terminal/stream`，WebSocket subprotocol 列表傳 `["asu-terminal-v1", "ticket.<ticket>"]`。Go 核對 `Host`、`Origin` 同票證，成功後協商 `asu-terminal-v1`。
3. Binary frame 係原始 PTY 位元組。JS 送鍵入位元組，Go 送終端機輸出。JS 嘅 text frame 用 `{"type":"resize","cols":120,"rows":25}`。Go 嘅 text frame 有 `type`，可以係 `ready`、`exit`（附 `code`）或 `error`（附 `message`）。
4. 每個分頁面板內每格各有一條 WebSocket 同一個 PTY。隱藏底部面板保留連線。關閉終端機、重新載入網頁或中斷連線時，Go 會關閉該 PTY。支援 Windows ConPTY 同 Linux PTY，使用目前帳戶嘅權限。

## 預覽與資產

Cherry Markdown 負責排版，KaTeX 喺遇到數學公式時才載入。Mermaid 圖塊由 Archyne 渲染成圖片，圖形畫布可將修改後嘅 Mermaid 程式碼寫回草稿。Archyne 喺沙箱 iframe 入面執行，父頁接收訊息時會核對來源視窗同 `null` origin。`Access-Control-Allow-Origin: null` 只用於需要支援沙箱讀取嘅 `/archyne/assets/` 靜態資產。

繼續閱讀 [Usage](usage.md) 或 [How to add custom function](custom-functions.md)。
