(() => {
  const preference = 'asu-editor:interface-language';
  const languages = ['zh-Hant', 'en', 'ja'];
  const picker = document.getElementById('interface-language');
  let language = 'zh-Hant';
  try {
    const saved = localStorage.getItem(preference);
    if (languages.includes(saved)) language = saved;
  } catch {}

  const messages = new Map(`
主選單|Main menu|メインメニュー
文件|File|ファイル
新增|New|新規作成
開啟…|Open…|開く…
快速開啟…|Quick Open…|クイックオープン…
指定編碼開啟…|Open with Encoding…|エンコードを指定して開く…
儲存|Save|保存
另存新檔…|Save As…|名前を付けて保存…
以管理員權限儲存…|Save as Administrator…|管理者権限で保存…
重新命名…|Rename…|名前を変更…
下載副本|Download a Copy|コピーをダウンロード
重新載入|Reload|再読み込み
指定編碼重新載入…|Reload with Encoding…|エンコードを指定して再読み込み…
文件編碼|File encoding|ファイルのエンコード
行尾格式|Line endings|改行コード
編輯器狀態列|Editor status bar|エディターのステータスバー
目前文件狀態|Current document status|現在のファイルの状態
第 {line} 行，第 {column} 欄|Line {line}, Col {column}|{line} 行、{column} 列
已選 {count}|{count} selected|{count} 文字を選択
跳到指定行…|Go to Line…|指定行へ移動…
行號或行號:欄號|Line or line:column|行番号または行番号:列番号
前往|Go|移動
切換語言模式…|Change Language Mode…|言語モードの変更…
語言模式|Language mode|言語モード
自動偵測（{language}）|Auto Detect ({language})|自動検出（{language}）
純文字|Plain Text|プレーンテキスト
用指定編碼重新載入|Reopen with Encoding|エンコードを指定して再読み込み
用指定編碼儲存|Save with Encoding|エンコードを指定して保存
套用|Apply|適用
編輯|Edit|編集
復原|Undo|元に戻す
重做|Redo|やり直す
搜尋及取代|Find and Replace|検索と置換
命令面板…|Command Palette…|コマンドパレット…
檢視|View|表示
顯示行號|Show Line Numbers|行番号を表示
標題大綱|Heading Outline|見出しアウトライン
掃描程式碼符號|Scan Code Symbols|コードシンボルをスキャン
編輯模式|Edit Mode|編集モード
預覽模式|Preview Mode|プレビューモード
雙欄模式|Split View|分割表示
禪模式|Zen mode|禅モード
下一個文件分頁|Next Document Tab|次のファイルタブ
上一個文件分頁|Previous Document Tab|前のファイルタブ
工作區|Workspace|ワークスペース
預設工作區|Default Workspace|既定のワークスペース
顯示工作區|Show Workspace|ワークスペースを表示
新增工作區…|New Workspace…|新規ワークスペース…
開啟資料夾為工作區…|Open Folder as Workspace…|フォルダーをワークスペースとして開く…
設定|Settings|設定
介面語言|Interface language|表示言語
主題|Theme|テーマ
Light|Light|ライト
字體與縮放…|Fonts and Zoom…|フォントと拡大率…
快捷鍵設定|Keyboard Shortcuts|キーボードショートカット
工具|Tools|ツール
說明|Help|ヘルプ
關於 ASU Editor|About ASU Editor|ASU Editor について
版本|Version|バージョン
平台|Platform|プラットフォーム
載入中…|Loading…|読み込み中…
開發版|Development build|開発ビルド
未能取得建置資料|Build information unavailable|ビルド情報を取得できませんでした
使用指南|User Guide|ユーザーガイド
更新記錄|Changelog|変更履歴
版權及第三方授權|Copyright and Third-Party Licenses|著作権とサードパーティーライセンス
下載設定範例|Download Example Config|設定例をダウンロード
文字工具…|Text Tools…|テキストツール…
AI 翻譯…|AI Translation…|AI 翻訳…
AI 寫作|AI Writing|AI ライティング
比較文件…|Compare Documents…|ファイルを比較…
開始錄製 Macro|Record Macro|マクロの記録を開始
停止錄製|Stop Recording|記録を停止
重播最近 Macro|Replay Last Macro|直前のマクロを再生
管理 Macro…|Manage Macros…|マクロを管理…
已開啟文件|Open Documents|開いているファイル
工作區操作|Workspace Actions|ワークスペースの操作
加入檔案|Add File|ファイルを追加
加入資料夾|Add Folder|フォルダーを追加
重新整理|Refresh|更新
更多工作區操作|More Workspace Actions|その他のワークスペース操作
目前工作區|Current Workspace|現在のワークスペース
工作區位置|Workspace Location|ワークスペース内の場所
上一層|Parent Folder|上の階層
工作區根目錄|Workspace Root|ワークスペースのルート
檔案及資料夾|Files and Folders|ファイルとフォルダー
Markdown 編輯器|Markdown Editor|Markdown エディター
目前未有標題。|No headings yet.|見出しがありません。
大綱|Outline|アウトライン
關閉 AI 寫作|Close AI Writing|AI ライティングを閉じる
內容建議|Suggestions|内容への提案
更新建議|Refresh Suggestions|提案を更新
開啟面板時，會自動將選取文字或游標附近的內容傳送給已設定的 AI 服務。|Opening this panel automatically sends the selection or nearby text to your configured AI provider.|このパネルを開くと、選択範囲またはカーソル周辺の内容が設定済みの AI サービスに自動送信されます。
分析的內容|Analyzed Content|分析した内容
（節錄）| (excerpt)|（抜粋）
分析的內容：{bytes} B{excerpt}|Analyzed content: {bytes} B{excerpt}|分析した内容：{bytes} B{excerpt}
正在讀取 AI 設定…|Loading AI settings…|AI 設定を読み込み中…
正在分析內容…|Analyzing content…|内容を分析中…
請先選取文字，或將游標移到有內容的段落。|Select text or move the cursor to a paragraph with content.|文字を選択するか、内容のある段落にカーソルを移動してください。
內容已變更，可更新建議。|The content has changed. Refresh suggestions to analyze it again.|内容が変更されました。提案を更新すると再分析できます。
建議已停止。|Suggestions stopped.|提案の生成を停止しました。
建議已更新。|Suggestions updated.|提案を更新しました。
關閉|Close|閉じる
操作|Action|操作
自訂／續改草稿|Custom Prompt / Revise Draft|指示を入力・下書きを修正
校對|Proofread|校正
潤色|Polish|推敲
續寫|Continue Writing|続きを書く
寫大綱|Write an Outline|アウトラインを作成
摘要|Summarize|要約
新增上下文|Add Context|コンテキストを追加
無|None|なし
選取文字|Selected Text|選択範囲
游標附近|Around Cursor|カーソル周辺
整份文件|Entire Document|ファイル全体
寫作要求|Writing Instructions|執筆の指示
例如：將語氣改得簡潔、禮貌|For example, make the tone concise and polite|例：簡潔で丁寧な文体にする
新對話|New Conversation|新しい会話
停止|Stop|停止
生成|Generate|生成
草稿|Draft|下書き
複製|Copy|コピー
插入|Insert|挿入
比較差異|Compare Changes|差分を比較
最近對話|Recent Conversation|最近の会話
編輯器視圖|Editor View|エディターの表示
預覽|Preview|プレビュー
雙欄|Split|分割
插入 Mermaid 模板|Insert Mermaid Template|Mermaid テンプレートを挿入
插入腳註|Insert Footnote|脚注を挿入
Mermaid 模板|Mermaid Templates|Mermaid テンプレート
流程圖|Flowchart|フローチャート
時序圖|Sequence Diagram|シーケンス図
狀態圖|State Diagram|状態遷移図
類圖|Class Diagram|クラス図
實體關係圖|Entity–Relationship Diagram|ER 図
架構圖|Architecture Diagram|アーキテクチャ図
甘特圖|Gantt Chart|ガントチャート
心智圖|Mind Map|マインドマップ
圖形畫布|Diagram Canvas|ダイアグラムキャンバス
開啟|Open|開く
新建檔案…|New File…|新規ファイル…
新建資料夾…|New Folder…|新規フォルダー…
加入目前文件|Add Current Document|現在のファイルを追加
工作區改名…|Rename Workspace…|ワークスペース名を変更…
改名…|Rename…|名前を変更…
加入其他工作區…|Add to Another Workspace…|別のワークスペースに追加…
移到其他工作區…|Move to Another Workspace…|別のワークスペースに移動…
從工作區移除|Remove from Workspace|ワークスペースから除外
刪除工作區…|Delete Workspace…|ワークスペースを削除…
從磁碟刪除…|Delete from Disk…|ディスクから削除…
載入編輯器…|Loading editor…|エディターを読み込み中…
命令面板|Command Palette|コマンドパレット
搜尋指令或已開啟文件|Search Commands or Open Documents|コマンドまたは開いているファイルを検索
搜尋指令、文件，或用 / 搜尋內容|Search commands or files, or type / to search text|コマンドやファイルを検索。本文の検索は /
搜尋結果|Search Results|検索結果
字體與縮放|Fonts and Zoom|フォントと拡大率
編輯字體|Editor Font|エディターのフォント
預設字體|Default Font|既定のフォント
預覽字體|Preview Font|プレビューのフォント
預設 CJK 字形|Default CJK Glyphs|既定の CJK 字形
HAN_T · 臺灣繁體|HAN_T · Traditional Chinese (Taiwan)|HAN_T · 繁体字中国語（台湾）
HAN_HK · 香港繁體|HAN_HK · Traditional Chinese (Hong Kong)|HAN_HK · 繁体字中国語（香港）
HAN_S · 簡體|HAN_S · Simplified Chinese|HAN_S · 簡体字中国語
Japanese · 日文|Japanese|日本語
Latin 字體覆蓋|Latin Font Override|欧文フォントを指定
沿用編輯／預覽字體|Use Editor / Preview Font|エディター・プレビューのフォントを使用
CJK 字體覆蓋|CJK Font Override|CJK フォントを指定
系統字體|System Font|システムフォント
等寬字體|Monospace|等幅
無襯線|Sans-serif|サンセリフ
襯線|Serif|セリフ
微軟正黑體|Microsoft JhengHei|Microsoft JhengHei
讀取系統字體|Detect System Fonts|システムフォントを検出
選擇字體…|Choose Font…|フォントを選択…
選擇字體|Choose Font|フォントを選択
搜尋字體|Search Fonts|フォントを検索
字體清單|Font List|フォント一覧
搵唔到符合嘅字體。|No matching fonts.|一致するフォントがありません。
開啟設定後可手動讀取系統字體。|Select Detect System Fonts to load locally installed fonts.|「システムフォントを検出」でローカルのフォントを読み込めます。
編輯及預覽文字縮放|Editor and Preview Text Zoom|エディターとプレビューの文字拡大率
重設|Reset|リセット
完成|Done|完了
取消|Cancel|キャンセル
名稱|Name|名前
目的工作區|Destination Workspace|移動先・追加先のワークスペース
確定|OK|OK
選擇編碼|Choose Encoding|エンコードの選択
編碼|Encoding|エンコード
繼續|Continue|続行
文字工具|Text Tools|テキストツール
執行|Run|実行
AI 翻譯|AI Translation|AI 翻訳
目標語言|Target Language|翻訳先の言語
英語|English|英語
日語|Japanese|日本語
簡體中文|Simplified Chinese|簡体字中国語
繁體中文|Traditional Chinese|繁体字中国語
廣東話|Cantonese|広東語
翻譯範圍|Translation Scope|翻訳範囲
所選範圍嘅文字會傳送到設定嘅 AI 服務。|The specified text will be sent to the configured AI service.|指定した範囲のテキストが設定済みの AI サービスに送信されます。
譯文預覽|Translation Preview|翻訳プレビュー
翻譯|Translate|翻訳
取代原文|Replace Original|原文を置換
比較寫作草稿|Compare Writing Draft|下書きを比較
原文|Original|原文
比較文件|Compare Documents|ファイルを比較
比較基準|Compare Against|比較対象
文件差異|Document Differences|ファイルの差分
比較|Compare|比較
管理 Macro|Manage Macros|マクロを管理
重播次數|Repeat Count|繰り返し回数
刪除|Delete|削除
以名稱儲存|Save with Name|名前を付けて保存
重播|Replay|再生
重新命名|Rename|名前を変更
新文件名稱|New File Name|新しいファイル名
Mermaid 圖形畫布|Mermaid Diagram Canvas|Mermaid ダイアグラムキャンバス
圖塊|Diagram Block|ダイアグラムブロック
開啟圖塊|Open Block|ブロックを開く
寫回草稿|Apply to Draft|下書きに反映
編輯器內置快捷鍵|Built-in Editor Shortcuts|エディター組み込みのショートカット
向左|Move Left|左へ移動
向上|Move Up|上へ移動
向下|Move Down|下へ移動
向右|Move Right|右へ移動
向後刪除|Backspace|前の文字を削除
向前刪除|Delete Forward|後ろの文字を削除
自動偵測|Auto Detect|自動検出
未搵到符號。|No symbols found.|シンボルが見つかりません。
用「檢視 → 掃描程式碼符號」建立大綱。|Choose View → Scan Code Symbols to build the outline.|「表示 → コードシンボルをスキャン」でアウトラインを作成できます。
目前文件類型未有符號大綱。|Symbol outlines are unavailable for this file type.|このファイル形式ではシンボルのアウトラインを利用できません。
文件已修改或切換，請重新掃描。|The document changed or switched. Scan again.|ファイルが変更されたか切り替わりました。再スキャンしてください。
未能掃描符號：{error}|Could not scan symbols: {error}|シンボルをスキャンできませんでした：{error}
{name}，有未儲存嘅變更|{name}, unsaved changes|{name}（未保存の変更あり）
關閉 {name}|Close {name}|{name} を閉じる
關閉文件|Close Document|ファイルを閉じる
{count} 行|Lines: {count}|{count} 行
另一個瀏覽器分頁已更新草稿，請下載目前變更。|Another browser tab updated the draft. Download your current changes.|別のブラウザータブで下書きが更新されました。現在の変更をダウンロードしてください。
草稿已存喺此瀏覽器|Draft saved in this browser|下書きをブラウザーに保存しました
就緒|Ready|準備完了
未能儲存瀏覽器草稿。|Could not save the browser draft.|ブラウザーに下書きを保存できませんでした。
關閉未儲存嘅文件？|Close unsaved document?|未保存のファイルを閉じますか？
關閉「{name}」會移除呢份草稿。|Closing “{name}” will discard this draft.|「{name}」を閉じると下書きが破棄されます。
草稿已變更，請重新開啟圖塊。|The draft changed. Reopen the diagram block.|下書きが変更されました。ダイアグラムブロックを開き直してください。
目前文件嘅磁碟版本|Current document on disk|現在のファイルのディスク上の版
目前文件：{name}|Current document: {name}|現在のファイル：{name}
比較緊…|Comparing…|比較中…
比較基準已無法取得。|The comparison baseline is no longer available.|比較対象を取得できなくなりました。
文件有差異。|The documents differ.|ファイルに差分があります。
文件內容相同。|The documents are identical.|ファイルの内容は同じです。
此副檔名會自動套用所需嘅行尾格式。|This extension automatically uses its required line endings.|この拡張子では所定の改行コードが自動適用されます。
下載 .md|Download .md|.md をダウンロード
文件操作未完成：{error}|File operation failed: {error}|ファイル操作に失敗しました：{error}
未能開啟：{files}|Could not open: {files}|開けませんでした：{files}
未能更新預設工作區：{error}|Could not update the default workspace: {error}|既定のワークスペースを更新できませんでした：{error}
重新載入文件？|Reload document?|ファイルを再読み込みしますか？
重新載入「{name}」會取代未儲存嘅內容。|Reloading “{name}” will discard unsaved changes.|「{name}」を再読み込みすると未保存の変更が破棄されます。
文件已再修改，請重新載入。|The document changed again. Reload it.|ファイルが再度変更されました。再読み込みしてください。
請用 Go 發行版轉換編碼。|Use the Go release to convert encodings.|エンコードの変換には Go 版を使用してください。
已要求瀏覽器下載 {name}|Browser download requested for {name}|ブラウザーに {name} のダウンロードを要求しました
已儲存 {name}|Saved {name}|{name} を保存しました
指定編碼開啟|Open with Encoding|エンコードを指定して開く
指定編碼重新載入|Reload with Encoding|エンコードを指定して再読み込み
主題：{name}|Theme: {name}|テーマ：{name}
最近文件|Recent Documents|最近のファイル
Markdown 內容|Markdown content|Markdown の内容
文件內容|Document content|ファイルの内容
編輯器啟動失敗。{error}|Editor failed to start. {error}|エディターを起動できませんでした。{error}
喺目前文件搜尋「{query}」|Search this document for “{query}”|現在のファイルで「{query}」を検索
搜尋目前文件|Search Current Document|現在のファイルを検索
全文搜尋|Full Text Search|全文検索
搵唔到符合嘅文件。|No matching documents.|一致するファイルがありません。
未有最近開啟嘅文件。|No recently opened documents.|最近開いたファイルがありません。
快速開啟|Quick Open|クイックオープン
搜尋已開啟或最近文件|Search open or recent documents|開いているファイルや最近のファイルを検索
操作 {name}|Actions for {name}|{name} の操作
未有工作區|No workspaces|ワークスペースがありません
{name}，{kind}|{name}, {kind}|{name}（{kind}）
失效|Unavailable|利用不可
資料夾|Folder|フォルダー
檔案|File|ファイル
更多操作|More Actions|その他の操作
{name}，更多操作|More actions for {name}|{name} のその他の操作
暫無項目。|No items yet.|項目がありません。
請新增工作區或開啟資料夾。|Create a workspace or open a folder.|ワークスペースを作成するか、フォルダーを開いてください。
移到其他工作區|Move to Another Workspace|別のワークスペースに移動
加入其他工作區|Add to Another Workspace|別のワークスペースに追加
新增工作區|New Workspace|新規ワークスペース
重新命名工作區|Rename Workspace|ワークスペース名を変更
刪除工作區？|Delete workspace?|ワークスペースを削除しますか？
會刪除「{name}」嘅工作區設定，檔案同資料夾會保留。|The settings for “{name}” will be deleted. Its files and folders will be kept.|「{name}」の設定を削除します。ファイルとフォルダーは保持されます。
刪除工作區|Delete Workspace|ワークスペースを削除
新建檔案|New File|新規ファイル
新建資料夾|New Folder|新規フォルダー
會永久刪除「{name}」同入面所有內容。|“{name}” and all its contents will be permanently deleted.|「{name}」とその内容をすべて完全に削除します。
會永久刪除「{name}」。|“{name}” will be permanently deleted.|「{name}」を完全に削除します。
{message} 其他工作區亦會失去呢個項目。|{message} This item will also be removed from other workspaces.|{message} 他のワークスペースからもこの項目が除外されます。
從磁碟刪除？|Delete from disk?|ディスクから削除しますか？
永久刪除|Delete Permanently|完全に削除
取消翻譯|Cancel Translation|翻訳をキャンセル
原文已變更，請重新開啟翻譯。|The source changed. Reopen the translation dialog.|原文が変更されました。翻訳ダイアログを開き直してください。
冇文字可以翻譯。|There is no text to translate.|翻訳するテキストがありません。
翻譯中…|Translating…|翻訳中…
翻譯服務回傳嘅格式有誤。|The translation service returned an invalid response.|翻訳サービスの応答形式が正しくありません。
譯文同原文相同。|The translation matches the original.|翻訳が原文と同じです。
AI 回覆中斷，請重試。|The AI response was interrupted. Try again.|AI の応答が中断されました。再試行してください。
請只選取一段連續文字。|Select a single continuous range of text.|連続した範囲を一つだけ選択してください。
原文超出輸入預算，請縮小範圍。|The source text exceeds the input limit. Select a smaller range.|原文が入力上限を超えています。範囲を縮小してください。
{bytes} B 原文{excerpt} · {budget} B 輸入預算 · 最多 3 輪近期對話|{bytes} B of source text{excerpt} · {budget} B input limit · up to 3 recent exchanges|原文 {bytes} B{excerpt} · 入力上限 {budget} B · 直近のやりとり最大 3 往復
（節錄）| (excerpt)|（抜粋）
生成草稿中…|Generating draft…|下書きを生成中…
已停止生成。|Generation stopped.|生成を停止しました。
請先選取要處理嘅文字。|Select the text to process first.|処理するテキストを先に選択してください。
已生成草稿 · 使用 {count} 輪先前對話|Draft generated using {count} prior exchanges|下書きを生成しました（過去のやりとり {count} 往復を使用）
原文已變更。可以複製草稿，或按目前原文重新生成。|The source changed. Copy the draft or regenerate it using the current text.|原文が変更されました。下書きをコピーするか、現在の原文から再生成してください。
已複製草稿。|Draft copied.|下書きをコピーしました。
無法自動複製。可選取草稿再複製。|Could not copy automatically. Select and copy the draft manually.|自動コピーできませんでした。下書きを選択してコピーしてください。
原文已變更，請按目前原文重新生成。|The source changed. Regenerate the draft from the current text.|原文が変更されました。現在の原文から再生成してください。
草稿已套用，可以撤銷。|Draft applied. You can undo this change.|下書きを適用しました。元に戻せます。
原文已變更，請重新生成。|The source changed. Regenerate the draft.|原文が変更されました。下書きを再生成してください。
呢份草稿可以插入。要取代原文，請選取原文再生成。|You can insert this draft. To replace the original, select it and generate again.|この下書きは挿入できます。原文を置換するには、原文を選択して再生成してください。
未能讀取磁碟草稿：{error}|Could not read drafts from disk: {error}|ディスクの下書きを読み込めませんでした：{error}
磁碟草稿已保存|Draft saved to disk|下書きをディスクに保存しました
另一個編輯器已更新磁碟草稿。可繼續用瀏覽器草稿，重新啟動後再同步。|Another editor updated the disk drafts. Keep using the browser drafts and restart to sync.|別のエディターがディスクの下書きを更新しました。ブラウザーの下書きを使い続け、再起動して同期できます。
未能保存磁碟草稿：{error}|Could not save drafts to disk: {error}|下書きをディスクに保存できませんでした：{error}
讀取中…|Loading…|読み込み中…
已讀取 {count} 個字體家族。|Font families found: {count}.|{count} 件のフォントファミリーを検出しました。
未能讀取系統字體，可以手動輸入字體名稱。|Could not detect system fonts. You can enter font names manually.|システムフォントを検出できませんでした。フォント名を手動で入力できます。
放大文字|Zoom In|文字を拡大
縮小文字|Zoom Out|文字を縮小
重設文字縮放|Reset Text Zoom|文字の拡大率をリセット
瀏覽器無法儲存 Macro。今次工作階段仍可重播。|The browser could not save the macro. You can still replay it in this session.|マクロをブラウザーに保存できませんでした。このセッション中は再生できます。
已達錄製上限，已保留前 500 步。|Recording limit reached. The first 500 steps were kept.|記録の上限に達しました。最初の 500 ステップを保持しました。
多游標及錄製期間嘅 Undo／Redo 暫未支援。已取消呢次錄製。|Multiple cursors and undo/redo are unavailable while recording. Recording canceled.|記録中は複数カーソルや「元に戻す」「やり直す」を使用できません。記録をキャンセルしました。
請先切換到單一游標或選取範圍。|Switch to one cursor or one selection first.|カーソルまたは選択範囲を一つにしてください。
● 正在錄製 Macro|● Recording macro|● マクロを記録中
已錄製 {count} 步。|Recorded steps: {count}.|{count} ステップを記録しました。
今次冇錄到操作。|No actions were recorded.|記録された操作はありません。
已停止錄製，並保留目前文件嘅步驟。|Recording stopped. The current document’s steps were kept.|記録を停止し、現在のファイルでの操作を保持しました。
文件或選取範圍已變更，請重新執行。|The document or selection changed. Run the action again.|ファイルまたは選択範囲が変更されました。再実行してください。
呢個文字工具已無法使用。|This text tool is no longer available.|このテキストツールは利用できなくなりました。
操作結果超過編輯器限制。|The result exceeds the editor’s size limit.|結果がエディターのサイズ上限を超えています。
文字工具目前只支援一個選取範圍。|Text tools support one selection at a time.|テキストツールは一つの選択範囲に対応しています。
編輯器拒絕套用呢次修改。|The editor rejected the change.|エディターが変更を拒否しました。
已完成文字操作。|Text operation complete.|テキスト操作が完了しました。
文字工具未完成：{error}|Text tool failed: {error}|テキストツールの実行に失敗しました：{error}
Macro 產生嘅文件太大。|The macro produced a document that is too large.|マクロで生成されたファイルが大きすぎます。
請減少重播次數，每次最多 5,000 步。|Reduce the repeat count. Each replay is limited to 5,000 steps.|繰り返し回数を減らしてください。1 回の再生につき最大 5,000 ステップです。
Macro 目前只支援一個選取範圍。|Macros support one selection at a time.|マクロは一つの選択範囲に対応しています。
正在重播 Macro…|Replaying macro…|マクロを再生中…
無法識別 Macro 步驟。|Unrecognized macro step.|認識できないマクロのステップです。
Macro 已重播 {count} 次。|Macro replays completed: {count}.|マクロを {count} 回再生しました。
Macro 未完成：{error}|Macro failed: {error}|マクロの実行に失敗しました：{error}
套用到目前文件。|Apply to the current document.|現在のファイルに適用します。
套用到選取文字。|Apply to the selected text.|選択したテキストに適用します。
最近錄製|Last Recording|直前の記録
請輸入 Macro 名稱。|Enter a macro name.|マクロ名を入力してください。
刪除 Macro？|Delete macro?|マクロを削除しますか？
會刪除「{name}」嘅錄製步驟。|The recorded steps for “{name}” will be deleted.|「{name}」の記録済みステップを削除します。
未能載入 SQL 格式化工具。|Could not load the SQL formatter.|SQL フォーマッターを読み込めませんでした。
XML 語法有誤。|Invalid XML syntax.|XML の構文が正しくありません。
XML 格式化目前只接受冇 DTD 嘅文件。|XML formatting only accepts documents without a DTD.|DTD を含まない XML ファイルを整形できます。
請輸入一個行內分隔符。|Enter a separator that fits on one line.|改行を含まない区切り文字を入力してください。
網址百分號編碼|URL Percent Encode|URL パーセントエンコード
網址百分號解碼|URL Percent Decode|URL パーセントデコード
轉成 Unicode 逸出|Escape as Unicode|Unicode エスケープに変換
解碼 Unicode 逸出|Decode Unicode Escapes|Unicode エスケープをデコード
轉成 HTML 字元參照|Encode HTML Character References|HTML 文字参照に変換
解碼 HTML 字元參照|Decode HTML Character References|HTML 文字参照をデコード
轉成 CSS 逸出|Escape for CSS|CSS エスケープに変換
解碼 CSS 逸出|Decode CSS Escapes|CSS エスケープをデコード
金額千位分隔|Add Thousands Separators|金額に桁区切りを追加
按分隔符對齊|Align by Separator|区切り文字で揃える
分隔符|Separator|区切り文字
按行排序|Sort Lines|行を並べ替え
排序方式|Sort Order|並べ替え順
升序|Ascending|昇順
降序|Descending|降順
升序及移除重複行|Ascending and Remove Duplicates|昇順に並べ替えて重複を削除
按數值排序|Numeric|数値順
格式化 JSON|Format JSON|JSON を整形
格式化 XML|Format XML|XML を整形
格式化 SQL|Format SQL|SQL を整形
SQL 方言|SQL Dialect|SQL 方言
通用 SQL|Generic SQL|汎用 SQL
簡繁轉換（OpenCC）|Simplified / Traditional Chinese (OpenCC)|簡体字・繁体字変換（OpenCC）
轉換方式|Conversion|変換方式
簡體 → 繁體|Simplified → Traditional Chinese|簡体字 → 繁体字
繁體 → 簡體|Traditional → Simplified Chinese|繁体字 → 簡体字
簡體 → 香港繁體|Simplified → Hong Kong Traditional Chinese|簡体字 → 香港繁体字
簡體 → 臺灣正體|Simplified → Taiwan Traditional Chinese|簡体字 → 台湾繁体字
簡體 → 臺灣正體及慣用詞|Simplified → Taiwan Traditional Chinese with Locale Vocabulary|簡体字 → 台湾繁体字・台湾の用語
无法加载 Markdown 编辑器。|Could not load the Markdown editor.|Markdown エディターを読み込めませんでした。
Archyne Mermaid 编辑画布|Archyne Mermaid Editor Canvas|Archyne Mermaid 編集キャンバス
正在打开画布…|Opening canvas…|キャンバスを開いています…
画布未能启动，请重新打开。|The canvas failed to start. Reopen it.|キャンバスを起動できませんでした。開き直してください。
点击「打开图块」继续。|Choose Open Block to continue.|「ブロックを開く」を選択して続行してください。
画布无法读取此图块。|The canvas could not read this block.|キャンバスがこのブロックを読み込めませんでした。
图码为空或包含会截断此 Mermaid 图块的围栏。|The diagram code is empty or contains a fence that closes this Mermaid block early.|ダイアグラムコードが空か、Mermaid ブロックを途中で閉じるフェンスが含まれています。
正在读取图码…|Reading diagram code…|ダイアグラムコードを読み込み中…
读取图码超时，请重试。|Reading the diagram timed out. Try again.|ダイアグラムの読み込みがタイムアウトしました。再試行してください。
正在載入 Archyne 預覽…|Loading Archyne preview…|Archyne プレビューを読み込み中…
Archyne 未能預覽呢個圖塊。可以查看源碼或用畫布開啟。|Archyne could not preview this block. View its source or open it in the canvas.|Archyne でこのブロックをプレビューできませんでした。ソースを表示するか、キャンバスで開いてください。
用 Archyne 開啟|Open in Archyne|Archyne で開く
生成 Mermaid 图形预览|Generate Mermaid Diagram Preview|Mermaid ダイアグラムのプレビューを生成
Archyne Mermaid 預覽|Archyne Mermaid Preview|Archyne Mermaid プレビュー
空白图块|Empty block|空のブロック
新建 Mermaid 图|New Mermaid Diagram|新規 Mermaid ダイアグラム
草稿中有未闭合的代码围栏。补全后才能新建图块。|The draft contains an unclosed code fence. Close it before adding a block.|下書きに閉じていないコードフェンスがあります。閉じてからブロックを追加してください。
选择一个 Mermaid 图块。|Choose a Mermaid block.|Mermaid ブロックを選択してください。
`.trim().split('\n').map(row => {
    const [message, en, ja] = row.split('|');
    return [message, {en, ja}];
  }));

  function t(message, values) {
    const localized = messages.get(message)?.[language] ?? message;
    return values ? localized.replace(/\{(\w+)\}/g, (token, name) => values[name] ?? token) : localized;
  }

  const sourceTranslations = {
    Find:['搜尋', '検索'],
    Replace:['取代', '置換'],
    next:['下一個', '次へ'],
    previous:['上一個', '前へ'],
    all:['全部', 'すべて'],
    'match case':['區分大小寫', '大文字と小文字を区別'],
    regexp:['正規表達式', '正規表現'],
    'by word':['全字相符', '単語全体に一致'],
    replace:['取代', '置換'],
    'replace all':['全部取代', 'すべて置換'],
    close:['關閉', '閉じる'],
    'current match':['目前符合項目', '現在の一致箇所'],
    'on line':['所在行', '行'],
    'replaced $ matches':['已取代 $ 個符合項目', '$ 件を置換しました'],
    'replaced match on line $':['已取代第 $ 行嘅符合項目', '$ 行目の一致箇所を置換しました'],
    'Go to line':['跳到指定行', '指定行へ移動'],
    go:['前往', '移動'],
    'Control character':['控制字元', '制御文字'],
    'folded code':['已摺疊嘅程式碼', '折りたたまれたコード'],
    unfold:['展開', '展開'],
    to:['至', 'から'],
    'Selection deleted':['已刪除選取文字', '選択範囲を削除しました'],
    Completions:['自動完成', '補完候補'],
  };
  const sourcePhrases = language === 'en' ? {} : Object.fromEntries(
    Object.entries(sourceTranslations).map(([key, translations]) => [key, translations[language === 'ja' ? 1 : 0]])
  );

  // Translate the static page before any document data or editor views are mounted.
  document.documentElement.lang = language;
  picker.value = language;
  if (language !== 'zh-Hant') {
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    while (walker.nextNode()) {
      const node = walker.currentNode;
      const message = node.nodeValue.trim();
      if (messages.has(message) && !node.parentElement.closest('[translate=no], script, style, textarea, code')) {
        node.nodeValue = node.nodeValue.replace(message, t(message));
      }
    }
    for (const element of document.querySelectorAll('[aria-label], [title], [placeholder]')) {
      for (const attribute of ['aria-label', 'title', 'placeholder']) {
        const message = element.getAttribute(attribute);
        if (messages.has(message)) element.setAttribute(attribute, t(message));
      }
    }
  }

  function saveLanguage(next) {
    if (!languages.includes(next) || next === language) return false;
    try {
      localStorage.setItem(preference, next);
      return true;
    } catch {
      picker.value = language;
      return false;
    }
  }

  window.asuI18n = {language, t, saveLanguage, sourcePhrases};
})();
