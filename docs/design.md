# 設計

ASU Editor 由 Go 啟動本機 HTTP 伺服器。Windows 嘅啟動順序係 Chromium 系列 App 視窗、WebView2 Evergreen、系統預設瀏覽器。Linux 先嘗試 Chromium App，之後使用系統瀏覽器。瀏覽器負責 Markdown 編輯、預覽同草稿，Go 負責本機文件、工作區同編碼轉換。`go:embed` 將 `public/` 打包入執行檔，發行版可以直接啟動。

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
| [`desktop_windows.go`](../cmd/asu-editor/desktop_windows.go) | 偵測 Chromium 系列瀏覽器並用 `--app` 啟動；失敗時在獨立程序初始化 WebView2，沿用同一個伺服器及網址。 |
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

前端由 [`requestAPI()`](../public/editor.js) 發出請求。Go 會核對 `Host`、`X-ASU-Request`，並喺寫操作核對 `Origin`。所有 API 回應都用 `Cache-Control: no-store`。以下係程式內部介面，擴充時應沿用現有 handler 同授權流程。

| 方法及路徑 | 用途 |
| --- | --- |
| `GET /api/features` | 檢查系統選檔及提權儲存能力。 |
| `POST /api/files` | 以 `action` 執行 `open`、`reopen`、`save`、`saveAs`、`rename`。 |
| `POST /api/decode?encoding=auto` | 接收文件位元組，回傳 UTF-8 Markdown 同偵測到嘅編碼。亦可指定編碼代碼。 |
| `POST /api/encode?encoding=<代碼>` | 接收 UTF-8 文字，輸出指定編碼嘅位元組。 |
| `POST /api/workspaces` | 工作區清單、成員管理、目錄瀏覽、磁碟操作。動作定義見 [`workspaces.go`](../internal/documents/workspaces.go)。 |
| `POST /api/recent` | `list` 讀最近清單、`visit` 調整最近次序、`position` 記錄行號。 |
| `POST /api/drafts` | 讀取未儲存草稿，或者以快照版本更新快取。 |
| `GET /api/fonts` | 讀取 Windows 或 Linux 本機字體家族。 |
| `POST /api/opencc` | 用內建模式調用 OpenCC 原生 CLI，回傳轉換文字。 |
| `POST /api/text-tools` | 用專用 adapter 調用 sort、diff 或 ctags。前端送入文字同固定選項，由 Go 管理暫存檔、參數同執行時限。 |

取消系統選檔會回 `204`，文件版本衝突會回 `409`。原生選檔能力不可用時，前端可以用瀏覽器選檔同下載。

## 預覽與資產

Cherry Markdown 負責排版，KaTeX 喺遇到數學公式時才載入。Mermaid 圖塊由 Archyne 渲染成圖片，圖形畫布可將修改後嘅 Mermaid 程式碼寫回草稿。Archyne 喺沙箱 iframe 入面執行，父頁接收訊息時會核對來源視窗同 `null` origin。`Access-Control-Allow-Origin: null` 只用於需要支援沙箱讀取嘅 `/archyne/assets/` 靜態資產。

繼續閱讀 [Usage](usage.md) 或 [How to add custom function](custom-functions.md)。
