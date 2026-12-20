# 如何新增自訂功能

本文適用於想修改 ASU Editor 原始碼的開發者。目前沒有從介面匯入自訂 JavaScript 的功能；以下例子都需要修改專案檔案，之後重新啟動或建置程式。

## 先揀入口

| 想做甚麼 | 修改位置 | 適用範圍 |
| --- | --- | --- |
| 新增主選單及命令面板指令 | [`public/index.html`](../public/index.html)、[`public/editor.js`](../public/editor.js)、[`public/i18n.js`](../public/i18n.js) | 可供 Markdown、純文字及原始碼模式使用。 |
| 新增 Markdown 工具列按鈕 | [`public/ui/markdown-editor.js`](../public/ui/markdown-editor.js)、[`public/i18n.js`](../public/i18n.js) | Cherry Markdown 工具列；純文字及原始碼模式不會顯示。 |
| 增加 Markdown 語法或圖塊 | [`public/ui/markdown-editor.js`](../public/ui/markdown-editor.js) | 影響 Markdown 的解析或預覽。 |
| 呼叫本機命令、讀寫檔案 | [`internal/documents/`](../internal/documents/) 及前端呼叫位置 | 需要 Go 後端；瀏覽器 JavaScript 不可直接執行本機程式。 |

`public/` 的 JavaScript 管理介面與編輯器；Go 管理本機 API。`plugins/*/plugin.json` 用來定位已由 Go 程式支援的本機工具；單獨新增 manifest 不會自動產生選單或令新工具可用。需要無障礙名稱、翻譯、主題或快捷鍵時，亦要一併更新對應介面。

## 開發與重新建置

1. 在專案根目錄執行 `go run ./cmd/asu-editor`。網頁資產在 Go 程式啟動時嵌入；修改 `public/` 後要停止並重新執行，然後重新整理視窗。
2. Windows 可執行 `powershell -File tools/package-windows-opencc.ps1 -IncludeLocalTools`；Linux 可執行 `sh tools/package-linux.sh amd64` 或 `sh tools/package-linux.sh arm64`。打包腳本會重新壓縮網頁資產，輸出到 `dist/`。目標已存在時請指定新的輸出位置。
3. 若手動使用 `-tags compressed` 建置，**每次修改 `public/` 後都要先執行** `go run ./tools/pack-assets`，否則會打包舊的 `public-assets.zip`。一般 `go run` 無須執行此步。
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

4. 在 `public/i18n.js` 加入 `前往文件開頭|Go to Start of Document|文書の先頭へ移動`，使介面切換語言後也有對應標籤。
5. 執行 `go run ./cmd/asu-editor`，開一份多行文件，將游標移到中間。先用選單執行一次，再用 `Ctrl+Shift+P` 搜尋 `top` 執行一次。檢查游標位置同文字內容。亦可以喺預覽模式試一次，確認會切返編輯畫面。

如果只想加入命令面板，可以喺同一個 `mountCommandPalette()` 加一個有 `label`、`category`、`run` 嘅指令物件。`keywords` 同 `detail` 分別提供搜尋別名同附加顯示文字。需要快捷鍵時，沿用 [`editor.js`](../public/editor.js) 嘅鍵盤事件入口，並更新選單上嘅 `<kbd>` 同 `aria-keyshortcuts`。檢查輸入法組字、已開啟對話框同瀏覽器保留鍵嘅情況。

## Markdown 語法或渲染

- 喺 [`public/index.html`](../public/index.html) 嘅 `#mermaid-template` 加選項，並喺 [`public/editor.js`](../public/editor.js) 嘅 `templates` 加同名鍵，即可新增 Mermaid 模板。現有處理函數會喺游標位置插入 Mermaid code fence。
- 要擴充語法，喺 [`public/ui/markdown-editor.js`](../public/ui/markdown-editor.js) 嘅 `markdownOptions()` 加入 `engine.customSyntax`。`preserveTimelineBody` 示範點樣用 `Cherry.createSyntaxHook()` 喺排版前處理文字。測試一般文字、縮排、引文同 fenced code block。
- 要新增 code fence renderer，將語言鍵加到 `engine.syntax.codeBlock.customRenderer`。Mermaid 嘅現行接法係 `window.aiwTaskDiagram.previewRenderer`，相關載入、失敗及預覽生命週期喺 [`public/ui/task-diagrams.js`](../public/ui/task-diagrams.js)。使用者文字應該經 `textContent` 或安全編碼處理。新增資產時，沿用 `public/` 嘅本機載入方式。

## 需要本機檔案或 Go API 嘅功能

1. 揀現有 API 邊界。文件操作放 [`internal/documents/handler.go`](../internal/documents/handler.go)，工作區放 [`workspaces.go`](../internal/documents/workspaces.go)，編碼放 [`internal/textencoding/encoding.go`](../internal/textencoding/encoding.go)。加 action 時可以重用原有請求驗證及錯誤處理。
2. 由 [`public/editor.js`](../public/editor.js) 嘅 `requestAPI()` 發請求。用 `fileRequest()` 調用文件 action，可以沿用 `204` 取消結果同錯誤顯示。帶本機副作用嘅文件操作通常經 `runFileOperation()` 執行，令按鈕禁用狀態同錯誤提示一致。
3. 驗證操作所需權限同資料。文件存檔沿用 `grant` 同 `revision`，工作區磁碟操作沿用成員路徑檢查。涉及刪除或丟棄草稿時，重用 `confirmAction()`。
4. 跑 `go test ./...`。如果改動檔案寫入，喺暫存目錄試正常操作、取消、版本衝突及失敗後嘅狀態。涉及系統選檔或提權時，分別喺 Windows 同 Linux 驗證平台行為。

## 由插件提供本機工具

[`plugins/opencc/plugin.json`](../plugins/opencc/plugin.json) 係目前嘅試點。`schema` 同 `id` 用嚟核對 manifest，`platforms` 以 `GOOS-GOARCH` 揀對應嘅 `executable` 同可選 `configDir`。兩個路徑都相對於插件目錄。執行檔喺自己同層嘅 `plugins/` 搵 manifest，開發時可用 `ASU_PLUGINS_DIR` 明確指定根目錄。

[`internal/plugins/locator.go`](../internal/plugins/locator.go) 負責查找同檢查路徑。實際操作由 Go 嘅工具 adapter 註冊，adapter 決定可接受嘅參數同點樣處理結果。OpenCC adapter 仍然經 `/api/opencc` 接收文字同轉換模式，命令面板及 Macro 可以沿用原有指令。

[`internal/documents/native_tools.go`](../internal/documents/native_tools.go) 示範三種回傳方式。sort 回傳取代文字並接上 Macro，diff 回傳可展示嘅比較結果，ctags 就回傳有名稱、類型及行號嘅符號清單。暫存輸入、程序參數同退出碼由固定 adapter 處理。

相關背景見 [設計](design.md)，啟動同操作見 [Usage](usage.md)。
