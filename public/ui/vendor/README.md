# Task editor browser assets

- Cherry Markdown 0.11.15, from `npm pack cherry-markdown@0.11.15`. Copy only the core UMD, minified stylesheet, Mermaid add-on UMD, and icon fonts from its published `dist`. The Apache-2.0 license and notices come from release source commit `8fcc548bf7d5bc2a82b874df510e8bb1589a9e51`.
- Mermaid 12.4.1, from `npm pack mermaid@12.4.1`. Copy `dist/mermaid.min.js` and `LICENSE` from the published archive.

- KaTeX 0.19.1, from `npm pack katex@0.19.1`. Copy the minified JS and stylesheet, WOFF2 fonts, and `LICENSE` from the published archive.
- SQL Formatter 15.8.2, from `npm pack sql-formatter@15.8.2`. Copy `dist/sql-formatter.min.js` and `LICENSE`. ASU Editor loads it when formatting SQL.
- The CodeMirror source editor bundle and dependency notices are in `source-editor/`. Build the bundle with the pinned lockfile in `tools/source-editor/` using `npm ci` and `npm run build`. Node.js is used for rebuilding assets only.
- The integrated terminal uses `@xterm/xterm@6.0.0` (`lib/xterm.js`, `css/xterm.css`) and `@xterm/addon-fit@0.11.0` (`lib/addon-fit.js`). The published UMD files are in `xterm-6.0.0/`. The corresponding MIT licenses are in the application’s `licenses/` directory.

The task form loads these files on opening the composer. Maven serves and packages them as static assets. There is no CDN dependency.
