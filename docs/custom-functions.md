# 如何新增自訂功能

本文適用於想修改 ASU Editor 原始碼的開發者。目前沒有從介面匯入自訂 JavaScript 的功能；以下例子都需要修改專案檔案，之後重新啟動或建置程式。

## 先揀入口

| 想做甚麼 | 修改位置 | 適用範圍 |
| --- | --- | --- |
| 新增主選單及命令面板指令 | [`public/index.html`](../public/index.html)、[`public/editor.js`](../public/editor.js)、[`public/i18n.js`](../public/i18n.js) | 可供 Markdown、純文字及原始碼模式使用。 |
| 新增 Markdown 工具列按鈕 | [`public/ui/markdown-editor.js`](../public/ui/markdown-editor.js)、[`public/i18n.js`](../public/i18n.js) | Cherry Markdown 工具列；純文字及原始碼模式不會顯示。 |
| 增加 Markdown 語法或圖塊 | [`public/ui/markdown-editor.js`](../public/ui/markdown-editor.js) | 影響 Markdown 的解析或預覽。 |
| 呼叫本機命令、讀寫檔案 | [`internal/documents/`](../internal/documents/) 及前端呼叫位置 | 需要 Go 後端；瀏覽器 JavaScript 不可直接執行本機程式。 |

`public/` 嘅 JavaScript 管理介面與編輯器，Go 管理本機 API。`plugins/*/plugin.json` 用來定位本機工具。有 `textTool` 宣告嘅插件會出現喺文字工具同命令面板。新增應用程式原生指令、翻譯、主題或快捷鍵時，更新對應介面。

## 開發與重新建置

1. 在專案根目錄執行 `go run ./cmd/asu-editor`。網頁資產在 Go 程式啟動時嵌入；修改 `public/` 後要停止並重新執行，然後重新整理視窗。
2. Windows 可執行 `& ./tools/package-windows.ps1 -IncludeLocalTools` 生成 ZIP。Linux 可執行 `sh tools/package-linux.sh amd64` 或 `sh tools/package-linux.sh arm64` 生成 `.tar.gz`。打包腳本會重新壓縮網頁資產，輸出到 `dist/`。目標已存在時請指定新的輸出位置。
3. 若手動使用 `-tags compressed` 建置，修改 `public/` 或 `languages/` 後要先執行 `go run ./tools/pack-assets` 更新 `public-assets.zip`。一般 `go run` 無須執行此步。
4. Windows 可攜套件要保留 `asu-editor.exe` 同層的 `plugins/`；Linux 解壓後亦要保留同層 `plugins/`。插件尋找方式見下方。

## 以「插入腳註」了解 Markdown 工具列

現有「插入腳註」是完整可用的例子，實作都在 [`public/ui/markdown-editor.js`](../public/ui/markdown-editor.js)：

1. `mountEditor()` 建立 Cherry Markdown；`addEditorModes()` 在工具列建立後執行。
2. `addToolbarButton()` 在 `.toolbar-left` 加入 `<button>`，設定 icon、提示文字、無障礙名稱和 click handler。它的 `mousedown` 保留編輯器選取範圍，讓使用者先選文字再按按鈕。
3. `insertFootnote(cherry)` 從 `cherry.getCodeMirror()` 取得目前編輯器和主選取範圍；它保留選取文字，在範圍末端插入 `[^編號]`，並在文件尾部加入腳註定義。
4. 同一次 `view.dispatch()` 同時插入參照和定義，把游標移到定義後方，然後 `view.focus()` 返回編輯。使用者可以輸入腳註內容並以 Undo 撤銷插入。
5. 編號會避開文件中已有的數字腳註標籤；定義之間保留空行，讓目前的 Cherry 版本可以分開辨識。

以下例子示範加一個「插入待辦」按鈕。這是供複製修改的例子，**不會自動加入程式**。

1. 在 `markdown-editor.js` 的 `addEditorModes()` 之前加入處理函數。這個簡單例子只處理主要選取範圍，並在目前位置加前綴：

   ```js
   function insertTodo(cherry) {
     const view = cherry.getCodeMirror();
     const {from, to} = view.state.selection.main;
     const selected = view.state.doc.sliceString(from, to);
     const insert = '- [ ] ' + selected;
     view.dispatch({
       changes:{from, to, insert},
       selection:{anchor:from + insert.length},
       userEvent:'input.todo',
       scrollIntoView:true,
     });
     view.focus();
   }
   ```

2. 在 `addEditorModes()` 取得 `toolbar` 後，參照現有腳註按鈕呼叫 `addToolbarButton()`：

   ```js
   addToolbarButton(toolbar, {
     label:t('插入待辦'),
     icon:'<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 6h4v4H4zM12 8h8M4 14h4v4H4zM12 16h8"/></svg>',
     run:() => insertTodo(cherry),
   });
   ```

   `icon` 應是程式內固定的 SVG，不能拼接使用者文字。按鈕樣式由 [`public/ui/editor-theme.css`](../public/ui/editor-theme.css) 的 `.task-toolbar-icon` 提供。工具列按鈕不會自動加入主選單或命令面板。

3. 在 [`public/i18n.js`](../public/i18n.js) 的 `messages` 加一行：`插入待辦|Insert Task|チェック項目を挿入`。第一欄必須與 `t('插入待辦')` 完全一致。
4. 重新啟動程式，先在空白文件和一般文字測試，再選取文字按按鈕。確認插入位置、游標、Undo、預覽及深淺主題；亦要確認純文字模式不會出現 Markdown 工具列。

如果功能需要處理多個游標、跨行選取、程式碼圍欄或已有 Markdown 語法，須明確設計各情況，不能直接假設主選取範圍已涵蓋所有內容。

## 以「前往文件開頭」為例

呢個指令只移動游標，適合作為第一個擴充。完成之後可以喺「編輯」選單或命令面板執行。

1. 喺 [`public/index.html`](../public/index.html) 嘅「編輯」下拉選單 `.app-menu-panel` 內，加一個具有唯一 ID 嘅按鈕。

   ```html
   <button id="go-document-start" type="button">前往文件開頭</button>
   ```

2. 喺 [`public/editor.js`](../public/editor.js) 嘅選單事件綁定區域，例如 `fresh.onclick` 附近，新增處理函數。`ensureEditing()` 會在需要時離開 Markdown 預覽模式，並回傳目前的 CodeMirror view。

   ```js
   byId('go-document-start').onclick = () => {
     const view = ensureEditing();
     view.dispatch({selection:{anchor:0}, scrollIntoView:true});
     view.focus();
   };
   ```

3. 命令面板會從主選單收集可用按鈕，並執行同一個處理函數。要支援其他搜尋字詞，可以喺 `mountCommandPalette()` 嘅 `keywords` 加入以下屬性。

   ```js
   'go-document-start': 'start top beginning 文件開頭',
   ```

4. 喺各個 `languages/*.toml` 嘅 `[messages]` 加入 `"前往文件開頭"` 嘅翻譯，使介面切換語言後也有對應標籤。
5. 執行 `go run ./cmd/asu-editor`，開一份多行文件，將游標移到中間。先用選單執行一次，再用 `Ctrl+Shift+P` 搜尋 `top` 執行一次。檢查游標位置同文字內容。亦可以喺預覽模式試一次，確認會切返編輯畫面。

如果只想加入命令面板，可以喺同一個 `mountCommandPalette()` 加一個有穩定 `id`、`label`、`category`、`run` 嘅指令物件。`keywords` 同 `detail` 分別提供搜尋別名同附加顯示文字。快捷鍵設定會列出有 ID 嘅指令。如需預設按鍵，喺 [`editor.js`](../public/editor.js) 嘅 `defaults` 登記同一個 ID。

## 加入介面語言

語言原檔喺 [`languages/`](../languages/)，包括 `zh_CN.toml`、`zh_TW.toml`、`zh_HK.toml`、`ja.toml` 同 `en.toml`。Windows 同 Linux 發行包使用 `.toml.gz`。要為已安裝嘅 ASU Editor 加語言，可以喺執行檔旁邊嘅 `languages/` 放入例如 `fr.toml` 或 `fr.toml.gz`，再重新載入頁面。同一目錄有同名嘅兩個格式時，優先用純文字檔。開發時可用 `ASU_LANGUAGES_DIR` 指定另一個語言目錄。

未設定介面語言時，ASU Editor 會先探測系統顯示語言。系統語言冇對應語言包，或者已選嘅語言包載入失敗，介面就用英文。已儲存嘅語言設定會保留，修復語言包後重新載入就可以恢復。

```toml
name = "Français"
cherry_base = "en_US"

[messages]
"文件" = "Fichier"
"退出" = "Quitter"
"要先儲存「{name}」嘅變更嗎？" = "Enregistrer les modifications de « {name} » ?"

[source]
"Find" = "Rechercher"

[cherry]
bold = "Gras"
```

`name` 會喺語言選單顯示。`[messages]` 用程式中 `t()` 嘅原文作鍵，翻譯時保留 `{name}` 等參數。`[source]` 同 `[cherry]` 可以補充原始碼編輯器同 Markdown 工具列嘅譯文。未譯嘅應用程式字串會用英文。

## Markdown 語法或渲染

- 喺 [`public/index.html`](../public/index.html) 嘅 `#mermaid-template` 加選項，並喺 [`public/editor.js`](../public/editor.js) 嘅 `templates` 加同名鍵，即可新增 Mermaid 模板。現有處理函數會喺游標位置插入 Mermaid code fence。
- 要擴充語法，喺 [`public/ui/markdown-editor.js`](../public/ui/markdown-editor.js) 嘅 `markdownOptions()` 加入 `engine.customSyntax`。`preserveTimelineBody` 示範點樣用 `Cherry.createSyntaxHook()` 喺排版前處理文字。測試一般文字、縮排、引文同 fenced code block。
- 要新增 code fence renderer，將語言鍵加到 `engine.syntax.codeBlock.customRenderer`。Mermaid 嘅現行接法係 `window.aiwTaskDiagram.previewRenderer`，相關載入、失敗及預覽生命週期喺 [`public/ui/task-diagrams.js`](../public/ui/task-diagrams.js)。使用者文字應該經 `textContent` 或安全編碼處理。新增資產時，沿用 `public/` 嘅本機載入方式。

## 需要本機檔案或 Go API 嘅功能

1. 揀現有 API 邊界。文件操作放 [`internal/documents/handler.go`](../internal/documents/handler.go)，工作區放 [`workspaces.go`](../internal/documents/workspaces.go)，編碼放 [`internal/textencoding/encoding.go`](../internal/textencoding/encoding.go)。加 action 時可以重用原有請求驗證及錯誤處理。
2. 由 [`public/editor.js`](../public/editor.js) 嘅 `requestAPI()` 發請求。文件操作用 `fileRequest(action, fields)`，收到 `null` 就當成使用者取消。用 `runFileOperation()` 包住文件操作，沿用控制項狀態同錯誤提示。請求欄位、回應格式同狀態碼見 [文件操作協議](design.md#文件操作協議)。
3. 驗證操作所需權限同資料。文件存檔沿用 `grant` 同 `revision`，工作區磁碟操作沿用成員路徑檢查。涉及刪除或丟棄草稿時，重用 `confirmAction()`。
4. 跑 `go test ./...`。如果改動檔案寫入，喺暫存目錄試正常操作、取消、版本衝突及失敗後嘅狀態。涉及系統選檔或提權時，分別喺 Windows 同 Linux 驗證平台行為。

## 本機 CLI 插件協議

插件放喺 `<插件根目錄>/<id>/plugin.json`，預設根目錄係 ASU Editor 執行檔旁邊嘅 `plugins/`。開發時可設 `ASU_PLUGINS_DIR` 指向專案嘅 `plugins/`，例如用 `go run` 時。以下係 `plugins/mytool/plugin.json` 嘅範例。

```json
{
  "schema": 1,
  "id": "mytool",
  "textTool": {
    "protocol": "asu-text-tool-v1",
    "label": "轉換大小寫",
    "options": {"lower": "轉做細楷", "upper": "轉做大楷"}
  },
  "platforms": {
    "windows-amd64": {"executable": "windows-amd64/mytool.exe"},
    "linux-amd64": {"executable": "linux-amd64/mytool"},
    "linux-arm64": {"executable": "linux-arm64/mytool"}
  }
}
```

`schema` 必須係數字 `1`，`id` 必須同 adapter 查找嘅 ID 一致。平台鍵用 Go 嘅 `GOOS-GOARCH`。每個支援平台要有 `executable`，有設定或資料目錄時可加 `configDir`。兩個路徑都相對於插件目錄，解開符號連結後亦要留喺目錄內。`executable` 要係普通檔案，`configDir` 要係目錄。Linux 嘅 CLI 要有執行權限。查找同驗證見 [`locator.go`](../internal/plugins/locator.go)。

### 內建工具嘅輸入同輸出

內建工具嘅 Go adapter 各自定義參數、暫存檔、輸出同退出碼。現有 adapter 用暫存檔傳入文字，讀取 UTF-8 stdout，並以 stderr 提供錯誤資訊。執行上限係 15 秒。sort、diff 同 ctags 喺插件缺失時會試 `PATH`。OpenCC 則依次用 `ASU_OPENCC`、平台插件、`PATH`。

| 入口 | 請求 JSON | CLI 同成功回應 |
| --- | --- | --- |
| `POST /api/opencc` | `{text, mode}`，`mode` 可用 `s2t`、`t2s`、`s2hk`、`s2tw`、`s2twp`。 | OpenCC 用 `-c <mode>.json -i <暫存檔>`，有 `configDir` 時由該目錄取設定。回 `{text}`。 |
| `POST /api/text-tools` | `{action:"sort", text, option}`。 | GNU sort 讀取暫存檔。選項可用 `ascending`、`descending`（`-r`）、`unique`（`-u`）、`numeric`（`-n`）。回 `{text}`。 |
| `POST /api/text-tools` | `{action:"diff", baseline, text}`。 | GNU diff 用 `-u` 比較兩個暫存檔。退出碼 `0` 代表相同，`1` 且冇 stderr 代表有差異。回 `{text, different}`。 |
| `POST /api/text-tools` | `{action:"symbols", text, option}`，`option` 係程式語言代碼。 | Universal Ctags 讀暫存來源檔，Go 從輸出取符號資料。回 `{symbols:[{name, kind?, line}]}`，`line` 由 1 開始。 |

### 加入自己嘅插件

**加入文字工具**可以直接用 `textTool`。放入 manifest 同當前平台嘅可執行檔，再重新載入編輯器。工具會喺「工具 → 文字工具」同命令面板出現，選項同名稱由 manifest 提供，可以錄入 Macro。可以省略 `options` 以提供單一操作。只應安裝信任嘅插件，CLI 以 ASU Editor 嘅帳戶權限執行。

| `asu-text-tool-v1` | 契約 |
| --- | --- |
| 啟動 | Go 直接執行 manifest 嘅 CLI，工作目錄係 CLI 所在目錄。有設定目錄時會提供 `ASU_PLUGIN_CONFIG_DIR`。 |
| stdin | 一個 UTF-8 JSON 物件，例如 `{"protocol":"asu-text-tool-v1","text":"Hello","option":"upper"}`。選項須同 manifest 一致。讀到 EOF 後處理。 |
| stdout | 輸出一個 UTF-8 JSON 物件。成功用 `{"text":"HELLO"}`，已識別嘅失敗可用 `{"message":"錯誤訊息"}`，兩種回應都以狀態 0 結束。 |
| stderr 同退出碼 | 診斷訊息寫 stderr。非零退出碼會令操作失敗，有 stderr 時優先顯示該訊息。 |
| 限制 | 每次調用最多 15 秒，輸入同輸出文字各最多 16 MiB，文字不可含 NUL。 |

**替換現有工具**時，沿用現有 ID 同平台 manifest，放入同 CLI 契約相容嘅程式。例如替換 `sort` 要接受上表嘅 GNU sort 參數。需要新嘅特權操作或自訂 UI 時，按功能加 Go 同前端介面。

開發時可用 `ASU_PLUGINS_DIR` 指向測試插件目錄。分發自訂工具時可以直接交付插件目錄。隨 ASU Editor 一齊發行時，要將執行檔、設定、運行庫同授權文件加入打包流程，並喺 Linux tarball 核對執行權限。[Linux 插件組裝](../tools/linux-plugins/main.go) · [tarball 權限](../tools/pack-linux-archive/main.go)

由專案根目錄用 PowerShell 啟動開發版時，可以咁指定插件根目錄。

```powershell
$env:ASU_PLUGINS_DIR = (Resolve-Path ./plugins).Path
go run ./cmd/asu-editor
```

Linux 或其他 POSIX shell 可以用 `ASU_PLUGINS_DIR="$PWD/plugins" go run ./cmd/asu-editor`。

相關背景見 [設計](design.md)，啟動同操作見 [Usage](usage.md)。
