# ASU Editor 版權及第三方授權

ASU Editor 原有程式同文件嘅版權歸各自權利人所有。發行包所用嘅第三方元件依照下列授權提供。

## 內嵌元件

| 元件 | 版權及授權文件 |
| --- | --- |
| Cherry Markdown 0.11.15 | [Cherry Markdown LICENSE](licenses/cherry-markdown.LICENSE) |
| Mermaid 12.4.1 | [Mermaid LICENSE](licenses/mermaid.LICENSE) |
| Mermaid 11.12.1（Markdown 匯出插件） | [Mermaid LICENSE](licenses/mermaid.LICENSE) |
| Goldmark 1.7.13（Markdown 匯出插件） | [Goldmark LICENSE](licenses/goldmark.LICENSE) |
| KaTeX 0.19.1（含字體） | [KaTeX LICENSE](licenses/katex.LICENSE) |
| SQL Formatter 15.8.2 | [SQL Formatter LICENSE](licenses/sql-formatter.LICENSE) |
| CodeMirror 編輯器及其相依元件 | [CodeMirror 授權及版權](licenses/source-editor.LICENSES.txt) |
| xterm.js 6.0.0 及 FitAddon 0.11.0 | [xterm.js LICENSE](licenses/xterm.LICENSE)、[FitAddon LICENSE](licenses/xterm-addon-fit.LICENSE) |
| 終端機後端相依元件 | [ConPTY wrapper LICENSE](licenses/conpty.LICENSE)、[Go PTY LICENSE](licenses/creack-pty.LICENSE)、[Gorilla WebSocket LICENSE](licenses/gorilla-websocket.LICENSE) |
| Archyne 圖形畫布及其相依元件 | [Archyne LICENSE](licenses/archyne.LICENSE)、[NOTICE](licenses/archyne.NOTICE)、[第三方元件清單](licenses/archyne.THIRD-PARTY-NOTICES.md) |
| Go 標準程式庫 | [Go LICENSE](licenses/go.LICENSE)、[PATENTS](licenses/go.PATENTS) |
| `golang.org/x/net`、`x/sys`、`x/text` | [Go x LICENSE](licenses/golang-x.LICENSE)、[PATENTS](licenses/golang-x.PATENTS) |
| Google safeopen | [safeopen LICENSE](licenses/safeopen.LICENSE) |
| go-toml v2.2.4 | [go-toml LICENSE](licenses/go-toml.LICENSE) |
| chardet | [chardet LICENSE](licenses/chardet.LICENSE) |
| Lorca | [Lorca LICENSE](licenses/lorca.LICENSE) |

Archyne 內嘅 Azure 圖示歸 Microsoft 所有，其使用及分發條款載於 [Archyne NOTICE](licenses/archyne.NOTICE) 同 [Microsoft Azure 圖示條款](https://learn.microsoft.com/azure/architecture/icons/#icon-terms)。

## 可選原生插件

| 插件 | 版權及授權文件 |
| --- | --- |
| OpenCC 1.4.2 | [OpenCC LICENSE](licenses/opencc.LICENSE)，Windows 插件目錄亦保留上游授權文件。 |
| GNU `sort`（textutils 2.1） | Free Software Foundation, Inc.，[GNU GPL v2](licenses/GPL-2.0.txt)，見 [GnuWin textutils 發行檔](https://sourceforge.net/projects/gnuwin32/files/coreutils/2.1/)。 |
| GNU `diff`（diffutils 2.7） | Free Software Foundation, Inc.，[GNU GPL v2](licenses/GPL-2.0.txt)，見 [GNU Diffutils](https://www.gnu.org/software/diffutils/)。 |
| Exuberant Ctags 5.8 | Darren Hiebert，[GNU GPL v2](licenses/GPL-2.0.txt)，見 [Exuberant Ctags Windows 源碼同執行檔](https://ctags.sourceforge.net/)。 |

`-IncludeLocalTools` 複製專案 `plugins/` 中嘅 GNU `sort`、GNU `diff` 同 Exuberant Ctags。本地執行檔嘅確切建置來源尚未核實。公開分發包含呢三個工具嘅包之前，請核實並提供同執行檔對應嘅完整源碼。上游連結用於識別元件版本。 [GNU GPL v2 條文](https://www.debian.org/legal/licenses/gpl2)
