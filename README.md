# ASU Editor

由 AIW-DE 任務編輯器抽出嘅本機文字編輯器。Markdown 用 Cherry Markdown、Mermaid、KaTeX 同 Archyne。純文字同原始碼用 CodeMirror，按副檔名揀語法模式。

## 技術文檔

- [設計](docs/design.md) 整體架構、模組職責、資料儲存同本機 API。
- [Usage](docs/usage.md) 安裝、啟動、文件及工作區操作同快捷鍵。
- [語言檔](languages/) 介面翻譯以 TOML 維護，發行版附帶 `.toml.gz`。新增語言檔到執行檔旁邊嘅 `languages/` 後，重新載入就可以揀。
- [如何新增自訂功能](docs/custom-functions.md) 新增工具列按鈕、選單指令、Markdown 擴充同 Go 功能嘅做法。
- [更新記錄](docs/ChangeLog) 已加入嘅功能同發行變更。
- [設定範例](config.example.toml) AI 供應商、金鑰來源同寫作預算。

## 發行版

發行包內嘅執行檔已包含全部網頁資產。用戶只需瀏覽器，毋須安裝 Node.js、Python 或 Go。

- **Windows x64**：解壓 `asu-editor-windows-amd64.zip`，開啟 `asu-editor.exe`。
- **Linux x64**：解壓 `asu-editor-linux-amd64.tar.gz`，喺終端執行 `./asu-editor`。
- **Linux ARM64**：解壓 `asu-editor-linux-arm64.tar.gz`，喺終端執行 `./asu-editor`。

Windows 會先嘗試以 Chrome、Chromium、Edge 或 Brave 開啟 App 視窗，然後嘗試 WebView2 Evergreen，最後使用系統預設瀏覽器。Linux 桌面會先嘗試 Chromium 系列 App 視窗，失敗時用 `xdg-open` 開啟預設瀏覽器。可用 `--browser` 直接開預設瀏覽器，或者用 `--no-browser` 只啟動伺服器。亦可以手動開啟終端顯示嘅網址，預設係 `http://127.0.0.1:4173`。

各個瀏覽器和 WebView2 使用獨立的瀏覽器資料，切換桌面視窗引擎時，先前保存在瀏覽器內的分頁和介面設定不會自動轉移。

Windows 發行版以視窗程式建置，啟動時不會顯示命令列視窗，也不會在終端顯示伺服器網址或診斷訊息。需要終端輸出時，可以使用下方的 `go run` 或一般 `go build` 建置。

伺服器只監聽本機，支援 Archyne 畫布所需嘅 CORS。可以用 `ASU_EDITOR_PORT` 改端口，或者設為 `0` 由系統揀可用端口。按 Ctrl+C 停止伺服器。

再次啟動時，預設會重用相同端口嘅 ASU Editor，並嘗試喚醒 Windows 嘅 WebView2 或 Chromium App 視窗。傳入文件會開啟文件分頁，傳入目錄會開啟對應嘅工作區。相對路徑以執行指令時所在嘅目錄為準。

```powershell
.\asu-editor.exe "D:\Notes\meeting.md" "D:\Projects\notes"
.\asu-editor.exe --new-instance "D:\Notes\another.md"
```

`--new-instance` 會用空閒端口啟動獨立伺服器同視窗。一般瀏覽器模式會沿用現有頁面接收路徑，視窗焦點由瀏覽器管理。

Windows x64 可以喺專案根目錄用 `& ./tools/package-windows.ps1` 建置便攜版，預設輸出 `dist/asu-editor-windows-amd64.zip`。腳本會先喺專案嘅 `plugins/opencc/windows-amd64/` 安裝所需嘅 OpenCC，再複製到發行包嘅 `plugins/`。加 `-IncludeLocalTools` 可一併打包 `sort`、`diff` 同 `ctags`。用 `-Destination` 可以指定另一個 ZIP 路徑。[Windows 打包腳本](tools/package-windows.ps1)

新 Macro 由內嵌編輯器提供，錄製記錄存喺瀏覽器。原始碼嘅 `macro/` 保留舊 EverEdit 腳本和參考資料。

Linux 發行包可以用 `sh tools/package-linux.sh amd64` 或 `sh tools/package-linux.sh arm64` 生成，包含 OpenCC、GNU sort、GNU diff 同 Universal Ctags，以及其 Linux 執行時依賴。首次打包會下載並校驗固定版本的 Alpine Linux 套件，下載檔會快取喺 `plugins/.linux-cache/`；之後可使用已驗證快取離線打包。兩個平台嘅發行包都附有 `docs/usage.md`、`docs/ChangeLog`、`config.example.toml`、`COPYRIGHT.md` 同 `licenses/`。Windows 用 `-Version`、Linux 用 `ASU_EDITOR_VERSION` 指定 About 顯示嘅發行版本。用戶亦可以喺「說明 → 關於 ASU Editor」查看或下載相關文件。

## 從原始碼啟動

用 Go 1.22 或更新版本喺專案目錄執行 `go run ./cmd/asu-editor`。改完 `public/` 後，重新執行便會嵌入資產。要建置執行檔，用 `go build -trimpath -o asu-editor ./cmd/asu-editor`，Windows 輸出檔名用 `asu-editor.exe`。跨平台建置時設定目標 `GOOS`、`GOARCH` 同 `CGO_ENABLED=0`。

Windows 如需建置不顯示命令列視窗的執行檔，可使用 `go build -trimpath -ldflags "-H=windowsgui" -o asu-editor.exe ./cmd/asu-editor`。

發行包腳本會自動壓縮內嵌網頁資源同語言檔。自行建置壓縮版時，先在專案根目錄執行 `go run ./tools/pack-assets`，再執行 `go build -tags compressed -trimpath -ldflags "-s -w -H=windowsgui" -o asu-editor.exe ./cmd/asu-editor`（Linux 移除 `-H=windowsgui`）。修改 `public/` 或 `languages/` 後要重新執行資源打包命令。一般 `go run` 和未加 `compressed` 標籤的建置仍會直接嵌入目前資源。

支援 `.go-build.jsonc` 嘅 `asu-go-build` 可以喺專案根目錄執行 `asu-go-build build all`。設定檔已指向 `./cmd/asu-editor`。

如果用舊版 `go-build`（`-help` 只列出 `-project` 同 `-output`），請切換去入口目錄先建置：

```powershell
cd cmd/asu-editor
go-build -project asu-editor -output ../../bin
```

## 編輯器操作

- 按 `Ctrl+Shift+P` 開啟命令面板（macOS 亦可用 `⌘⇧P`），或者揀「編輯 → 命令面板」。輸入功能名或已開啟嘅檔名，用方向鍵同 `Enter` 選擇。輸入 `/關鍵字` 再按 `Enter`，就會搜尋目前文件內容。
- 按 `Ctrl+E` 或揀「文件 → 快速開啟」，可以搜尋已開啟同最近訪問過嘅文件。最近記錄存喺 `~/.config/asu-editor/recently`，每行一個絕對路徑，可加 `:行號`（由 1 開始）。重新開啟已關閉嘅文件會跳到記錄嘅行號。
- 按 `Ctrl+Tab`／`Ctrl+Shift+Tab` 切換下一個／上一個已開啟嘅文件分頁。如果瀏覽器攔截按鍵，可以用 `Alt+PageDown`／`Alt+PageUp`，或者用「檢視」選單。按 `Ctrl+/` 開啟快捷鍵設定。
- 用「檢視 → 標題大綱」或 `Ctrl+Alt+O` 切換右邊嘅大綱。點擊標題可以跳去對應位置。macOS 用 `Control+Shift+O`。
- 用「文件 → 新增」開空白分頁，或用「文件 → 開啟」一次選取多份文件。點文件分頁切換，按「×」關閉。瀏覽器會保留已開啟嘅分頁同各自嘅草稿。
- Go 版會自動偵測檔案編碼。「文件」選單內可以指定編碼開啟或重新載入。更改「文件編碼」後儲存，就會用新編碼寫出檔案。短檔案可能無法可靠偵測，可以手動選擇。
- 「儲存」或 Ctrl+S 會寫返目前文件。「另存新檔」會揀新路徑，「重新命名」會改原檔名。新建草稿首次儲存會開啟「另存新檔」。
- 「以管理員權限儲存」會先確認原檔路徑，或者為新文件揀路徑，再由作業系統要求授權。Windows 使用 UAC。Linux 系統檔案視窗需要 Zenity 或 KDialog，提升權限亦需要 Polkit 嘅 `pkexec`；冇檔案視窗時可以上載同下載檔案。
- 用 Mermaid 模板插入圖，或者開「圖形畫布」編輯既有圖塊。按「寫回草稿」將圖碼存返 Markdown。
- Markdown 預覽由 Cherry Markdown 排版，Mermaid 圖塊由 Archyne 繪製。可以喺圖塊切換去源碼頁籤。
- 用「設定 → 主題」切換 ASU、HUD、RPG 同 Light。HUD 同 RPG 沿用 AIW-DE 嘅配色，Light 為淺色介面。選擇會記喺此瀏覽器。
- 用「設定 → 字體與縮放」分開設定編輯同預覽字體。可以揀建議字體，或者輸入本機已安裝嘅字體名稱。文字縮放由 60% 到 200%，亦可以喺命令面板搵「放大文字」、「縮小文字」或「重設文字縮放」。設定會記喺此瀏覽器。

## 工作區

用「工作區」選單新增工作區，或者用「開啟資料夾為工作區」一步加入資料夾。左邊側欄可以切換工作區，頂部圖示用嚟加入檔案、加入資料夾同重新整理。右鍵點擊檔案、資料夾或清單空白處可開啟操作選單，亦可以用項目右側嘅「更多」圖示。工作區設定存於 `~/.config/asu-editor/workspaces.json`，Windows 嘅 `~` 係使用者主目錄。

- 按 `Ctrl+Alt+W` 顯示或隱藏工作區。macOS 用 `Control+Shift+W`。
- 「加入其他工作區」可以共用同一個檔案或資料夾。「移到其他工作區」會同時從原工作區移除成員關係。兩個操作都保留磁碟原路徑。
- 「刪除工作區」同「從工作區移除」只會改設定。「從磁碟刪除」會要求確認，刪除資料夾時會一併刪除入面嘅內容，其他工作區亦會受影響。
- 喺工作區改名會改磁碟上嘅名稱，並同步更新其他工作區嘅參照。
- 揀檔案同資料夾使用系統檔案視窗。Linux 桌面需有 Zenity 或 KDialog。

## 從邊度改

- `cmd/asu-editor/` 處理命令列參數、啟動 HTTP 伺服器同開啟瀏覽器。
- `internal/web/` 負責靜態檔案、CORS、快取同壓縮。專案根目錄嘅 `assets.go` 將 `public/` 嵌入 Go 執行檔。
- `internal/documents/` 負責文件同工作區 API、系統檔案視窗同存檔；`internal/textencoding/` 負責編碼偵測同轉換。
- `public/index.html`、`public/editor.css` 管理頁面同介面。
- `public/editor.js` 處理檔案、草稿同工具欄操作。
- `public/ui/markdown-editor.js` 管理 Cherry 設定，`public/ui/task-diagrams.js` 負責 Archyne 畫布同預覽。
- `public/ui/vendor/` 同 `public/archyne/` 包含第三方檔案及其授權。
[^1]

[^1]:
