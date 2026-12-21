# Usage

## 啟動

| 系統 | 操作 |
| --- | --- |
| Windows x64 | 解壓 `asu-editor-windows-amd64.zip`，開啟 `asu-editor.exe`。 |
| Linux x64／ARM64 | 解壓相應嘅 `.tar.gz`，喺終端執行 `./asu-editor`。 |

Windows 同 Linux 會先嘗試用已安裝嘅 Chrome、Chromium、Edge 或 Brave 開啟 App 視窗，之後用系統預設瀏覽器。關閉 Chromium App 視窗會結束本次編輯器同伺服器。

各瀏覽器用各自嘅設定檔保存分頁同介面設定。

Windows 發行版不會開啟命令列視窗，亦不會在終端顯示網址或診斷訊息。需要終端輸出時，可使用 `go run` 或一般 `go build` 建置。

預設網址係 `http://127.0.0.1:4173`，亦可以用終端顯示嘅網址。用 `--browser` 直接開預設瀏覽器，用 `--no-browser` 只啟動伺服器。`ASU_EDITOR_PORT` 可以改端口，設做 `0` 就會由系統分配可用端口。按 `Ctrl+C` 停止伺服器。

由原始碼啟動需要 Go 1.22 或更新版本。喺專案根目錄執行以下命令。

```sh
go run ./cmd/asu-editor
```

手動建置可以用 `go build -trimpath -o asu-editor ./cmd/asu-editor`。Windows 輸出檔名用 `asu-editor.exe`。修改 `public/` 之後重新執行或建置，先會用到新資產。`asu-go-build` 嘅配置見 [README](../README.md)。

Windows 若要自行建置沒有命令列視窗的版本，請用 `go build -trimpath -ldflags "-H=windowsgui" -o asu-editor.exe ./cmd/asu-editor`。

發行包會自動壓縮內嵌資源同語言檔。自行建置壓縮版時，先執行 `go run ./tools/pack-assets`，再加 `-tags compressed` 建置。修改 `public/` 或 `languages/` 後要重新執行打包命令。

Linux 在 Chromium App 不可用時以 `xdg-open` 開瀏覽器，系統檔案視窗用 Zenity 或 KDialog，管理員儲存用 `pkexec`。缺少桌面選檔工具時，可以用瀏覽器選檔及下載。

## 環境變數

### 執行 Asu Editor

| 變數 | 用途同預設 |
| --- | --- |
| `ASU_MD2HTML` | 指定 Markdown 匯出工具嘅執行檔。預設先搵 `plugins/md2html` 平台插件，再查 `PATH`。HTML、PDF 同 DOCX 共用呢個轉換步驟。 |
| `ASU_PANDOC` | 指定 DOCX 匯出用嘅 Pandoc 執行檔。預設查 `PATH` 上嘅 `pandoc`。 |
| `ASU_PLUGINS_DIR` | 指定插件根目錄。預設係執行檔旁邊嘅 `plugins/`。 |
| `ASU_LANGUAGES_DIR` | 指定額外語言檔目錄，代替查找執行檔旁邊嘅 `languages/`。同名語言檔可以覆蓋內置版本。 |
| `ASU_EDITOR_PORT` | 本機伺服器端口，預設 `4173`。設為 `0` 就由系統揀可用端口。`--new-instance` 亦會自行揀端口。 |
| `LORCACHROME` | 優先嘗試指定嘅 Chromium 系瀏覽器執行檔，用嚟開編輯器 App 視窗。PDF 匯出另由 `md2html` 偵測瀏覽器。 |
| `ASU_OPENCC` | 指定 OpenCC 執行檔。預設先搵 OpenCC 平台插件，再查 `PATH`。 |
| `ASU_OPENCC_CONFIG_DIR` | 指定 OpenCC 設定同詞庫目錄。預設用插件設定或 OpenCC 原有設定。 |

Windows PowerShell 可以喺啟動前設定，例如要試用另一份匯出工具：

```powershell
$env:ASU_MD2HTML = 'D:\Tools\md2html.exe'
.\asu-editor.exe --new-instance
```

呢個設定會傳畀由目前 PowerShell 啟動嘅程式。已經運行緊嘅 Asu Editor 實例會繼續用原本嘅環境變數。

### AI、資料庫同插件

| 變數或設定 | 用途 |
| --- | --- |
| `OPENAI_API_KEY` | OpenAI 預設金鑰來源，可喺 TOML 用 `ai.openai.api_key_env` 改名。 |
| `DEEPSEEK_API_KEY` | DeepSeek 預設金鑰來源，可用 `ai.deepseek.api_key_env` 改名。 |
| `ASU_CODEX_API_KEY` | Codex 預設 API 金鑰來源，可用 `ai.codex.api_key_env` 改名。 |
| `CODEX_HOME` | 冇指定 Codex API 金鑰或 `auth_file` 時，用呢個目錄搵 `auth.json`。預設係 `~/.codex/`。 |
| 連線設定嘅 `address_env` | 用戶自訂環境變數名稱，提供完整資料庫連線網址。`ASU_TEAM_POSTGRES_URL` 係下文範例用嘅名稱。 |
| `ASU_PLUGIN_CONFIG_DIR` | 自訂文字插件有 `configDir` 時，由 Asu Editor 傳畀插件程序。 |

### 打包

| 變數 | 用途同預設 |
| --- | --- |
| `ASU_MERMAID_TOOLS_SOURCE` | Windows 同 Linux 打包時用嚟建置 `md2html` 嘅 Go 原始碼目錄。預設係專案旁邊嘅 `mermaid-tools/go`。Windows 亦可以用 `-MermaidToolsSource`。 |
| `ASU_EDITOR_VERSION` | Linux 打包時設定「關於」顯示嘅版本。Windows 用打包腳本嘅 `-Version`。 |

## 資料庫

用「工具 → 資料庫…」設定連線同輸出格式，再複製 DSL 範本或者開成新查詢分頁。查詢喺編輯器執行。請為你用到嘅資料庫安裝相應客戶端。

| 類型 | 外部插件 | 連線格式 | 執行內容 |
| --- | --- | --- | --- |
| SQLite | `sqlite3`（需支援 `-safe` 同 `-json`） | `sqlite:///D:/data/demo.sqlite` 或 `sqlite:///home/me/demo.sqlite` | SQLite SQL |
| PostgreSQL | `psql`（需支援 `--csv`） | `postgresql://user@localhost:5432/mydb` | PostgreSQL SQL |
| MySQL | `mysql` | `mysql://user@localhost:3306/mydb` | MySQL SQL |
| Redis | `redis-cli`（需支援 `--json` 同 `-e`） | `redis://localhost:6379/0`，亦支援 `rediss://` | `SET asu:demo "Hello Redis"`、`GET asu:demo` 等命令 |
| MongoDB | `mongosh` | `mongodb://localhost:27017/mydb`，亦支援 `mongodb+srv://` | `db.asu_demo.find({}).limit(100)`，亦支援 Extended JSON 命令 |

連線網址入面嘅空格同保留字元要用百分號編碼，例如 SQLite 檔名嘅空格寫成 `%20`。面板同舊有連線設定亦支援 SQLite 原始路徑同 MySQL DSN。MongoDB 面板嘅資料庫名稱會覆蓋網址入面嘅名稱。

### 由編輯器執行

喺文件開頭寫註釋，之後撳 `Ctrl+Enter`（macOS 亦可用 `⌘Enter`），或者選「工具 → 執行文件查詢」。會執行註釋後面嘅內容。SQL 用 `--`、Redis 用 `#`、MongoDB 用 `//`。以下例子會開一個新 HTML 預覽分頁，顯示結果表格。

```sql
-- @connect sqlite:///D:/data/demo.sqlite
-- @output html
SELECT id, name FROM asu_demo ORDER BY id;
```

| 註釋 | 用途 |
| --- | --- |
| `@connect` 或 `@profile` | 填連線網址，或者填 TOML 連線 ID，二揀一。 |
| `@database` | MongoDB 可用呢項覆蓋連線網址或設定檔入面嘅資料庫名稱。 |
| `@output` | `html`、`csv`、`text` 或 `json`。預設 HTML，亦可由 `@file` 嘅副檔名推斷。HTML 結果會先顯示表格，可以切返原碼。 |
| `@file` | 直接寫檔。相對路徑以已儲存嘅查詢文件所在資料夾計。未儲存嘅分頁用絕對路徑。 |
| `@mode` | SQL 預設 `rows`。指定 `affected` 可回傳寫入影響列數。 |

例如加 `-- @file reports/users.csv`，結果會直接寫入檔案。目的資料夾需要存在。如果 `users.csv` 已經存在，就另存為 `users_20261222101112.csv`。同一秒再撞名會加 `_2`、`_3`。含密碼嘅連線可用 `@profile` 引用，方便將查詢文件分享畀同事。

### 設定外部插件

面板嘅「查詢範例」提供新增、查詢、更新同刪除嘅範本。要睇 SQL 寫入影響列數，可以喺查詢頭加 `@mode affected`。Redis 每次執行一條命令，亦可輸入 `["SET","asu:demo","Hello Redis"]`。

MongoDB 可以直接用 `db.users.find({ active: true }).limit(10)`、`db.users.insertOne({ name: "Ada" })`、`db.users.updateOne({ name: "Ada" }, { $set: { active: true } })` 或者 `db.users.deleteOne({ name: "Ada" })`。一次執行一條操作，參數可以用物件、陣列、基本值、`ObjectId("…")` 同 `ISODate("…")`。其他支援嘅方法包括 `findOne`、`insertMany`、`updateMany`、`deleteMany` 同 `aggregate`。`find()` 可以接 `sort()`、`skip()` 同 `limit()`。需要指定額外命令選項時，可以直接寫原有嘅 Extended JSON 命令。`.mongo` 保留 JSON 語法高亮同 `//` 註釋。

每次執行都會開一個獨立客戶端程序。每次最多保留 1,000 列，同時受欄數、資料量同 30 秒執行時間限制。大量資料可以喺查詢加 `LIMIT` 或者縮窄條件。

插件會先試 `~/.config/asu-editor/config.toml` 配置嘅執行檔，再試 `plugins/<客戶端>/plugin.json`，最後查 `PATH`。Windows 設定檔位於 `%USERPROFILE%\.config\asu-editor\config.toml`。同一份設定檔亦可以指定額外客戶端參數同常用連線，含密碼嘅完整網址可由環境變數讀取。

```toml
[database.connections.local]
label = "Local SQLite"
kind = "sqlite"
address = "sqlite:///D:/data/demo.sqlite"

[database.connections.team]
label = "Team PostgreSQL"
kind = "postgres"
address_env = "ASU_TEAM_POSTGRES_URL"

[database.clients.postgres]
executable = 'C:\Program Files\PostgreSQL\17\bin\psql.exe'

[database.clients.redis]
executable = "/usr/bin/redis-cli"
# args = ["--cacert", "/home/me/certs/redis-ca.pem"]
```

客戶端設定 ID 係 `sqlite`、`postgres`、`mysql`、`redis` 同 `mongo`。插件 manifest 嘅 ID 則用客戶端名，例如 `psql`。要將已有客戶端放入插件目錄，可以按現有插件格式填相對路徑。

## 文件同編碼

AI、資料庫、快捷鍵同 Terminal 共用 `~/.config/asu-editor/config.toml`。升級時會匯入以前 `asu-edit/config.toml` 嘅設定，重複項目以新目錄已有嘅值為準。舊檔會保留為 `config.toml.migrated`。

喺 Markdown 分頁揀「文件 → 匯出 Markdown 為 HTML／PDF／Word」，瀏覽器會下載目前草稿，包括仲未儲存嘅修改。HTML 內置 Mermaid，離線開檔就可以睇圖。PDF 會用本機嘅 Chrome、Edge 或 Chromium。已儲存文件目錄同子目錄入面嘅相對圖片會內嵌，HTTP(S) 圖片維持連結。

Word（DOCX）需要本機裝咗 Pandoc。文字、表格同支援嘅圖片會匯出做可編輯文件，Mermaid 會保留為程式碼區塊。Pandoc 同 `md2html` 可以由 `PATH` 搵到，亦可以用 `ASU_PANDOC` 同 `ASU_MD2HTML` 指定位置。打包會喺相鄰嘅 `mermaid-tools/go` 原始碼建置 `md2html`，亦可用 `ASU_MERMAID_TOOLS_SOURCE` 指定來源。

1. 用「文件 → 開啟」選擇一份或多份檔案，或者用「新增」開空白分頁。
2. 用「儲存」寫返目前文件。新文件第一次儲存會請你揀位置。「另存新檔」會寫去另一個路徑，「下載副本」交俾瀏覽器處理。
3. 用「重新命名」修改本機檔名。用「以管理員權限儲存」時，系統會要求授權。
4. 遇到亂碼時，揀「指定編碼重新載入」。想轉換檔案編碼，就改「文件編碼」再儲存。短檔案可以手動指定編碼，提高讀取準確度。

分頁同偏好會喺目前瀏覽器保留。未儲存草稿亦會寫到 `~/.config/asu-editor/cache/`，重啟時可從磁碟還原。暫存檔會用目前文件編碼，冇指定時用 UTF-8。指定編碼無法完整表示原文時，快取會用 UTF-8 保留內容。正式儲存或放棄草稿會清理相應快取，下載副本會保留草稿。工作區及最近文件記錄都跟本機使用者設定。

Markdown 文件可用預覽同圖形畫布。開啟 `.c`、`.cpp`、`.h`、`.java`、`.py`、`.js`、`.ts`、`.sql` 等檔案會自動揀語法高亮，並喺首次使用時載入原始碼編輯器。`.txt` 同其他未有專用高亮嘅副檔名以純文字開啟。

編輯 `.html` 或 `.htm` 時，用「檢視 → HTML 預覽」睇目前草稿嘅整頁效果，包括 CSS、圖片同表單控制項。已儲存嘅文件可以載入同一資料夾同子資料夾入面嘅樣式、圖片同字體。撳「重新載入」可更新外部資源，撳「顯示 HTML 原碼」可返去編輯。預覽入面可以填寫表單，JavaScript 同表單提交會由沙箱封鎖。

Markdown 圖片可用 `http://`、`https://` 網址或 `data:image/…` 內嵌資料。瀏覽器會直接載入預覽入面嘅外部圖片。

Markdown 工具列的「插入腳註」會在游標或選取文字後加入腳註參照，在文件末尾新增對應定義，並將游標移至定義供輸入內容。腳註定義之間需要空行；程式會避開文件內已有的數字標籤。

新文件預設 LF。開啟已有文件時會識別 LF、CRLF 或 CR，亦可喺「文件 → 行尾格式」改格式。`.bat`、`.cmd` 自動用 CRLF，`.sh` 自動用 LF。另存新檔會按最終檔名判斷。

底部狀態列會顯示目前行欄、選取範圍、編碼、行尾同語言模式。撳行欄位置或按 `Ctrl+G`，可輸入行號或 `行號:欄號`。撳編碼可以指定編碼重新載入或儲存，行尾可以直接切換。撳語言名可改目前分頁嘅語法模式，揀「自動偵測」會按副檔名決定。

## 快速開啟、搜尋同導航

| 功能 | 快捷鍵或選單 |
| --- | --- |
| 命令面板 | `Ctrl+Shift+P`（macOS 亦可用 `⌘⇧P`），或「編輯 → 命令面板」。 |
| Quick Open | `Ctrl+E` 或「文件 → 快速開啟」。可按檔名或路徑搜尋。 |
| 下一個／上一個文件分頁 | `Ctrl+Tab`／`Ctrl+Shift+Tab`，備用 `Alt+PageDown`／`Alt+PageUp`，亦可用「檢視」選單。 |
| 儲存 | `Ctrl+S`（macOS 亦可用 `⌘S`），或「文件 → 儲存」。 |
| 關閉目前文件分頁 | `Ctrl+W` 或「文件 → 關閉文件」。有變更時，可揀儲存、唔儲存或取消。儲存失敗或者取消另存時，分頁會保留。 |
| 退出 | `Ctrl+Q` 或「文件 → 退出」。退出前會逐份確認未儲存文件。 |
| 快捷鍵設定 | `Ctrl+/` 或「設定 → 快捷鍵設定」。 |
| 兩段式快捷鍵 | 先按 `Ctrl+M`，放手後兩秒內按下一組鍵。按 `Esc` 取消。 |
| 顯示／隱藏右邊大綱 | `Ctrl+Alt+O`（macOS 用 `Control+Shift+O`），或「檢視 → 標題大綱」。 |
| 顯示／隱藏左邊工作區 | `Ctrl+Alt+W`（macOS 用 `Control+Shift+W`），或「工作區 → 顯示工作區」。 |

命令面板支援搜尋功能同已開啟文件。輸入 `/關鍵字` 再按 `Enter`，就會用編輯器嘅搜尋功能查找目前文件內容。命令面板同 Quick Open 都可以用方向鍵選擇，按 `Enter` 執行，按 `Esc` 關閉。如果瀏覽器攔截快捷鍵，可以用表入面嘅選單入口。

快捷鍵設定入面可以按指令名、指令 ID 或按鍵搜尋。每個指令可綁多組按鍵，按按鍵旁邊嘅「×」可以逐個移除。「恢復預設」會還原該指令嘅預設值。用介面修改會寫入 `~/.config/asu-editor/config.toml`，Windows 用 `%USERPROFILE%\.config\asu-editor\config.toml`。亦可以直接修改檔案，再重新載入編輯器。

```toml
[shortcuts]
"save-document" = ["Ctrl+S", "Ctrl+M S"]
"toggle-terminal" = ["Ctrl+J", "Ctrl+M T"]
"close-document" = ["Ctrl+W"]
"toggle-outline" = []
```

指令 ID 見快捷鍵設定。空陣列清除該指令嘅所有按鍵，刪除設定項目就使用預設值。兩段式按鍵中間用一個空格分隔。
原本使用 `Ctrl+M` 嘅 Markdown 公式指令改為 `Ctrl+M M`。

Quick Open 優先列出已開啟嘅分頁，預設選中上一個訪問過嘅分頁。重開已關閉嘅本機文件時，會讀取磁碟目前內容，再跳到記錄嘅行號。`~/.config/asu-editor/recently` 每行係 `<絕對路徑>[:行號]`。以下係 Windows 同 Linux 嘅記錄例子。

```text
D:\notes\project.md:24
/home/user/notes/index.md
```

## 工作區

1. 用「工作區 → 新增工作區」，或者用「開啟資料夾為工作區」將指定資料夾加為根項目。
2. 用左邊側欄嘅選擇器切換工作區。頂部圖示可以加入檔案、加入資料夾同重新整理。
3. 右鍵點擊項目，或者按項目旁邊嘅「⋯」，可以開啟、改名、加入或移到其他工作區。選擇資料夾後可以新建檔案或資料夾。
4. 「從工作區移除」或「刪除工作區」會保留磁碟原檔。「從磁碟刪除」要先確認，資料夾入面嘅內容亦會一併刪除。

一個檔案或資料夾可以同時屬於多個工作區。喺工作區之間移動只改成員關係，同一磁碟路徑會保留。喺側欄改名係實際磁碟改名，其他工作區嘅參照亦會更新。

預設工作區直接列出嘅文件係臨時項目。關閉文件嘅最後一個分頁後，該項目會自動移除，磁碟原檔同其他工作區嘅參照會保留。

## 預覽同外觀

- 用「檢視」切換編輯、預覽、雙欄或全螢幕。窄視窗一次顯示一個側欄。
- Markdown 工具列橫向空間唔夠時，按向下箭頭可以直排睇到收起嘅工具。
- 用「檢視 → 顯示行號」切換 Markdown 同原始碼編輯器左邊嘅行號。預設顯示，設定會喺目前瀏覽器保留。
- 用「插入 → 畫圖」開新畫布，撳「寫回草稿」就會喺文件末尾加一個 Mermaid 圖塊。亦可以用 Mermaid 模板插入圖塊，或者開「圖形畫布」調整已有圖塊。畫布會揀游標所在嘅圖塊，或者第一個可用圖塊，亦可以用下拉選單切換。
- 用「設定 → 主題」揀配色。用「設定 → 字體與縮放」分開設定編輯同預覽字體，同時調整兩邊嘅文字縮放。範圍係 60% 到 200%。可以輸入本機已安裝嘅字體名稱，留空就用預設。

- 「字體與縮放」可讀取系統字體，亦可以手動輸入名稱。Latin 同 CJK 覆蓋會優先於編輯／預覽字體。預設 CJK 字形可揀 HAN_T、HAN_HK、HAN_S 或 Japanese，英文、俄文及其他文字會用系統 fallback。

## 終端機

用 `Ctrl+J` 或「檢視 → 終端機」開合底部面板。首次打開會開一個終端機。用「新增終端機」開獨立分頁，或者用「左右分屏」或「上下分屏」喺目前分頁開另一格。點擊任何一格可切換，按「關閉目前終端機」結束該格。隱藏面板會保留全部終端機。

將滑鼠移到工具列圖示上方，或者用鍵盤聚焦圖示，就會顯示按鈕提示。

Windows 自動按 **PowerShell 7 → Windows PowerShell 5.1 → cmd** 揀預設 shell。偵測到 Git Bash 或可用嘅 WSL 發行版時，亦會列出相應嘅設定檔。Linux 預設用目前帳戶嘅 `SHELL`，搵唔到時用 `/bin/sh`。留空起始目錄時，有本機文件就用該文件嘅目錄，否則用使用者主目錄。

喺 Terminal 工具列揀設定檔，再按新增或分屏，新開嘅一格會用所選 shell。撳齒輪開「管理終端機設定檔」，可以揀預設設定檔，或者用範本新增同編輯。參數用 JSON 字串陣列輸入，每個參數獨立一項。起始目錄如有填寫，要用現有嘅絕對路徑。介面會寫入同快捷鍵共用嘅 `~/.config/asu-editor/config.toml`（Windows 用 `%USERPROFILE%\.config\asu-editor\config.toml`）。

以下範例亦可以直接貼入 TOML。將 `Ubuntu` 改成 `wsl --list --quiet` 顯示嘅發行版名稱，Git Bash 同起始目錄則按本機路徑修改。想用自動次序時，喺介面揀「自動揀選」，或者刪除 `default_profile`。

```toml
[terminal]
default_profile = "powershell7"

[terminal.profiles.git-work]
name = "Git Bash 工作區"
executable = 'C:\Program Files\Git\bin\bash.exe'
args = ["--login", "-i"]
starting_directory = 'D:\Projects'

[terminal.profiles.ubuntu]
name = "Ubuntu (WSL)"
executable = "wsl.exe"
args = ["--distribution", "Ubuntu", "--cd", "~"]
```

PowerShell 7 同 5.1 可用 `["-NoLogo"]` 收起啟動畫面。想用乾淨嘅 PowerShell session，可以另加 `"-NoProfile"`。cmd 用空陣列 `[]` 就會直接開互動 shell。

## Macro 同文字工具

用「工具 → 開始錄製 Macro」，喺目前文件內移動游標、選取、輸入文字或執行文字工具，再揀「停止錄製」。用「重播最近 Macro」執行剛錄低嘅操作，或者用「管理 Macro」命名、揀重播次數及刪除。已命名嘅 Macro 亦可喺命令面板搜尋。重播由目前游標或選取範圍開始，結果可用一次 Undo 還原。已儲存嘅 Macro 會記喺目前瀏覽器。

「工具 → 文字工具」提供網址及 Unicode 字符轉換、金額千位分隔、按指定分隔符對齊、JSON／XML／SQL 格式化同簡繁轉換。有選取時處理選取文字，冇選取就處理成份文件。

簡繁轉換會優先用 `ASU_OPENCC` 指定嘅原生 CLI，然後搵 EXE 同層 `plugins/opencc/` 嘅平台插件，最後搵系統 `PATH`。可以用 `ASU_PLUGINS_DIR` 改插件根目錄，或者用 `ASU_OPENCC_CONFIG_DIR` 指定設定及詞庫目錄。Windows x64 便攜版可喺專案根目錄用以下命令建置。預設生成 `dist/asu-editor-windows-amd64.zip`，解壓後開啟資料夾內嘅 `asu-editor.exe`。

```powershell
& ./tools/package-windows.ps1
```

第一次打包時，如果 `plugins/opencc/windows-amd64/` 缺少整個平台目錄，腳本會下載 OpenCC 1.4.2 Windows x64 portable ZIP，核對 SHA-256，再解壓到該目錄。亦可以用 `-OpenCCArchive <路徑>` 提供同一個 ZIP。之後打包會沿用該目錄。

Linux 發行包預設包含 OpenCC、GNU sort、GNU diff、Universal Ctags 及所需執行時函式庫，支援 amd64 和 arm64。首次執行 `sh tools/package-linux.sh amd64` 或 `sh tools/package-linux.sh arm64` 時會下載並核對固定版本的 Alpine Linux 套件，快取於 `plugins/.linux-cache/`。解壓後請保留與 `asu-editor` 同層的 `plugins/` 資料夾；插件不可用時仍可使用系統 `PATH` 中的相容工具。

Windows ZIP 預設內置 OpenCC、GNU sort、GNU diff 同 ctags。用 `-Minimal -Destination dist/asu-editor-windows-amd64-minimal.zip` 可以打包只附 OpenCC 執行檔嘅輕量版。插件欠缺時，會再搵 `PATH` 上嘅相容工具。排序功能需要 GNU sort。

| 指令 | 用法 |
| --- | --- |
| **按行排序** | 喺「工具 → 文字工具 → 按行排序」，或者用 `Ctrl+Shift+P` 搜尋「按行排序」或 `sort`。有選取時排序所選文字，想排序完整行就先選取整行。冇選取時排序目前文件。支援升序、降序、升序及移除重複行，同埋按行首數值排序。可以錄入 Macro。 |
| **比較文件** | 喺「工具 → 比較文件」揀另一個分頁、磁碟版本或者 Git HEAD。預設左右並排，會標出行內改動。可以切換做 GNU diff 嘅統一差異。 |
| **掃描程式碼符號** | 開啟支援的原始碼文件時會在背景自動掃描，右側大綱列出 ctags 回傳的符號，撳一下就跳到對應行。自動掃描限於 1 MiB 以內的文件；較大的文件及編輯後的內容可用「檢視 → 掃描程式碼符號」手動更新。TypeScript／TSX 需要支援 TypeScript 嘅 ctags，例如 Universal Ctags。 |

左右並排時，左邊係比較基準，右邊係目前分頁，會包括未儲存嘅改動。撳中間嘅箭嘴可以將嗰段基準套用到目前分頁，可以用「復原」撤銷，儲存時先寫入檔案。要同 Git HEAD 比較，請將 `git` 加入 `PATH`，並喺編輯器開啟一份已提交嘅文件。Git HEAD 係目前 checkout 嘅 commit。

## AI 翻譯

喺「工具 → AI 翻譯」或命令面板開啟。支援英語、日語、簡體中文、繁體中文同廣東話。有選取時預設翻譯選取文字，亦可以切換到整份文件。揀好語言再撳「翻譯」，確認譯文後撳「取代原文」，可以用 Undo 復原。所選範圍嘅文字會傳到設定嘅 AI 服務。

可以由「說明 → 關於 ASU Editor」下載 [設定範例](../config.example.toml)，複製到 `~/.config/asu-editor/config.toml`。Windows 用 `%USERPROFILE%\.config\asu-editor\config.toml`。翻譯同寫作共用 `[ai]`，`provider` 揀 `openai`、`deepseek` 或 `codex`。每次請求都會重讀設定。

```toml
[ai]
provider = "openai"
timeout_seconds = 300

[ai.openai]
model = "gpt-5-mini"
# api_key_env = "OPENAI_API_KEY"
# api_key = "your-key"
# base_url = "https://api.openai.com/v1"

[ai.deepseek]
model = "deepseek-v4-flash"
# api_key_env = "DEEPSEEK_API_KEY"
# api_key = "your-key"
# base_url = "https://api.deepseek.com"

[ai.codex]
# model = "your-codex-model"  # 用 API key 時必填；用檔案登入時可沿用 Codex 預設
# api_key_env = "ASU_CODEX_API_KEY"
# api_key = "your-openai-api-key"
# executable = 'C:\path\to\codex.exe'
# auth_file = 'C:\path\to\auth.json'
```

`api_key` 有填就優先使用，否則讀取 `api_key_env` 指定嘅變量。未改變量名時，預設分別係 `OPENAI_API_KEY`、`DEEPSEEK_API_KEY`、`ASU_CODEX_API_KEY`。環境變量須由啟動 ASU Editor 嘅程序繼承。模型名稱要用所選賬戶有權限使用嘅模型。

Codex 後端會啟動本機 `codex app-server`，有 API key 時使用 OpenAI API，否則使用 `$CODEX_HOME/auth.json`（預設 `~/.codex/auth.json`）嘅檔案登入。可以用 `executable` 或 `auth_file` 指定完整路徑。OpenAI 同 DeepSeek 後端由 ASU Editor 直接連線，所需設定同 key 留喺 Go 後端。

已有設定可將 `[ai_translation]` 同旗下所有子節改名為 `[ai]` 同 `[ai.*]`。舊設定仍可沿用。如果兩節同時存在，會完整採用 `[ai]`。

## AI 寫作

由「工具 → AI 寫作」或命令面板開啟右側面板。可以校對、潤色、續寫、寫大綱、摘要，或者用自訂要求來回修改草稿。建議及草稿會以 Markdown 排版顯示，複製和套用仍使用原始 Markdown。草稿可以複製、插入，或者比較差異後取代原文。套用後可撤銷。如果原文喺生成期間改咗，請重新生成再套用。

開啟面板時，會自動將選取文字或游標附近段落傳送到已設定的 AI 服務，並顯示語法、用詞等建議；原始碼模式會按目前語言提供相關函數或 API 的使用例子。自動分析最多取 2 KiB；選取範圍過大時改取游標附近內容，輸入預算較細時會再縮短。可以展開「分析的內容」查看實際送出的文字，或按「更新建議」重新分析。沒有內容時不會發送請求；建議不會自動修改文件。切換文件時會分析新文件的對應內容，關閉面板會停止請求。

第一輪預設使用選取文字或游標附近嘅段落。游標附近最多取 2 KiB，輸入預算較細時會再縮短。全文只喺手動揀「整份文件」時傳送，超出預算會提示改用較細範圍。每次完成後，「新增上下文」會回到「無」。跟進時最多帶三輪近期指令同草稿，舊原文片段不會另行重傳。對話按文件分開，留喺當前頁面記憶體。面板可以停止正在生成嘅請求。

寫作沿用上面 `[ai]` 嘅供應商、模型、key 同逾時設定。寫作預算放喺同一份 `config.toml` 嘅 `[ai_writing]`。

```toml
[ai_writing]
max_input_bytes = 8192
max_output_tokens = 2048
```

輸入預算計入指令、原文、近期對話同封裝預留量，以 UTF-8 位元組計算。各模型嘅實際 token 數會有差異。OpenAI 同 DeepSeek 會收到輸出 token 上限。Codex App Server 由編輯器限制可見草稿長度，模型計費 token 由供應商計算。

繼續閱讀 [設計](design.md) 或 [如何新增自訂功能](custom-functions.md)。
