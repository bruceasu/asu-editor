(() => {
  const {t} = window.asuI18n;
  const sqlAsset = '/ui/vendor/sql-formatter-15.8.2/sql-formatter.min.js';
  let sqlLoad;

  function loadSQL() {
    if (sqlLoad) return sqlLoad;
    sqlLoad = new Promise((resolve, reject) => {
      const script = document.createElement('script');
      script.src = sqlAsset;
      script.onload = () => resolve(window.sqlFormatter);
      script.onerror = () => { script.remove(); reject(Error(t('未能載入 SQL 格式化工具。'))); };
      document.head.append(script);
    }).catch(error => { sqlLoad = undefined; throw error; });
    return sqlLoad;
  }

  function formatJSON(text, tabSize) {
    JSON.parse(text);
    // Preserve the source tokens, including large numbers, duplicate keys and string escapes.
    const tokens = text.match(/"(?:\\[\s\S]|[^"\\])*"|[{}\[\]:,]|[^\s{}\[\]:,"]+/g) || [];
    const indent = ' '.repeat(tabSize);
    let level = 0;
    let output = '';
    for (let i = 0; i < tokens.length; i++) {
      const token = tokens[i];
      if (token === '{' || token === '[') {
        output += token;
        if (tokens[i + 1] === (token === '{' ? '}' : ']')) output += tokens[++i];
        else output += '\n' + indent.repeat(++level);
      } else if (token === '}' || token === ']') {
        output += '\n' + indent.repeat(--level) + token;
      } else if (token === ',') {
        output += ',\n' + indent.repeat(level);
      } else {
        output += token === ':' ? ': ' : token;
      }
    }
    return output + (text.endsWith('\n') ? '\n' : '');
  }

  function formatXML(text, tabSize) {
    const xml = new DOMParser().parseFromString(text, 'application/xml');
    if (xml.documentElement.localName === 'parsererror' && xml.documentElement.namespaceURI === 'http://www.mozilla.org/newlayout/xml/parsererror.xml') {
      throw Error(t('XML 語法有誤。'));
    }
    if (xml.doctype) throw Error(t('XML 格式化目前只接受冇 DTD 嘅文件。'));
    const indent = ' '.repeat(tabSize);
    function indentElement(element, depth, preserve) {
      const space = element.getAttributeNS('http://www.w3.org/XML/1998/namespace', 'space');
      preserve = space === 'preserve' || (preserve && space !== 'default');
      const children = [...element.childNodes];
      const mixed = children.some(node => node.nodeType === Node.CDATA_SECTION_NODE || (node.nodeType === Node.TEXT_NODE && node.data.trim()));
      for (const child of element.children) indentElement(child, depth + 1, preserve || mixed);
      if (preserve || mixed || !children.some(node => node.nodeType !== Node.TEXT_NODE)) return;
      for (const child of children) {
        if (child.nodeType === Node.TEXT_NODE) child.remove();
        else child.before('\n' + indent.repeat(depth + 1));
      }
      element.append('\n' + indent.repeat(depth));
    }
    indentElement(xml.documentElement, 0, false);
    const serializer = new XMLSerializer();
    const declaration = text.match(/^\s*(<\?xml\s[^?]*\?>)/)?.[1];
    const output = [...xml.childNodes].map(node => serializer.serializeToString(node)).join('\n');
    return (declaration ? declaration + '\n' : '') + output + (text.endsWith('\n') ? '\n' : '');
  }

  const graphemes = new Intl.Segmenter(undefined, {granularity:'grapheme'});
  function columnWidth(text, tabSize) {
    let width = 0;
    for (const {segment} of graphemes.segment(text)) {
      if (segment === '\t') width += tabSize - width % tabSize;
      else if (/^[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Hangul}\p{Extended_Pictographic}\u3000-\u303f\uff01-\uff60]/u.test(segment)) width += 2;
      else width++;
    }
    return width;
  }

  function align(text, separator, tabSize) {
    if (!separator || /[\t\r\n]/.test(separator)) throw Error(t('請輸入一個行內分隔符。'));
    let width = 0;
    const lines = text.split('\n').map(line => {
      const at = line.indexOf(separator);
      if (at < 0) return line;
      const left = line.slice(0, at).trimEnd();
      const column = columnWidth(left, tabSize);
      width = Math.max(width, column);
      return {left, column, right:line.slice(at + separator.length).trimStart()};
    });
    return lines.map(line => typeof line === 'string' ? line : line.left + ' '.repeat(width - line.column + 1) + separator + (line.right ? ' ' + line.right : '')).join('\n');
  }

  function unicodeCharacter(match, digits, radix) {
    const point = parseInt(digits, radix);
    return point > 0 && point <= 0x10ffff && (point < 0xd800 || point > 0xdfff) ? String.fromCodePoint(point) : match;
  }

  function createTools(openCC, sortLines) {
    return [
      {id:'url-encode', label:t('網址百分號編碼'), keywords:'url encode uri 字符转义', transform: text => encodeURIComponent(text)},
      {id:'url-decode', label:t('網址百分號解碼'), keywords:'url decode uri 字符解码', transform: text => decodeURIComponent(text)},
      {id:'unicode-escape', label:t('轉成 Unicode 逸出'), keywords:'unicode escape 字符转义', transform: text => text.replace(/[^\x20-\x7e]/g, char => `\\u${char.charCodeAt(0).toString(16).padStart(4, '0')}`)},
      {id:'unicode-unescape', label:t('解碼 Unicode 逸出'), keywords:'unicode unescape 字符解码', transform: text => text.replace(/\\+u([0-9a-f]{4})/gi, (match, code) => {
        const slashCount = match.length - 5;
        return slashCount % 2 ? '\\'.repeat(slashCount - 1) + String.fromCharCode(parseInt(code, 16)) : match;
      })},
      {id:'html-encode', label:t('轉成 HTML 字元參照'), keywords:'html entity encode 字符转义', transform: text => text.replace(/[^\u0000-\u007f]/gu, char => `&#${char.codePointAt(0)};`)},
      {id:'html-decode', label:t('解碼 HTML 字元參照'), keywords:'html entity decode 字符解码', transform: text => text.replace(/&#(?:x([0-9a-f]+)|(\d+));/gi, (match, hex, decimal) => unicodeCharacter(match, hex || decimal, hex ? 16 : 10))},
      {id:'css-escape', label:t('轉成 CSS 逸出'), keywords:'css unicode escape 字符转义', transform: text => text.replace(/[^\u0000-\u007f]/gu, char => `\\${char.codePointAt(0).toString(16)} `)},
      {id:'css-unescape', label:t('解碼 CSS 逸出'), keywords:'css unicode unescape 字符解码', transform: text => text.replace(/\\([0-9a-f]{1,6})(?:\r\n|[\t\n\f\r ])?/gi, (match, code) => unicodeCharacter(match, code, 16))},
      {id:'money', label:t('金額千位分隔'), keywords:'money currency number commas 金额', transform: text => text.replace(/(^|[^\w.,])([+-]?)(\d{4,})(\.\d+)?(?![\w.,])/g,
        (_, prefix, sign, whole, fraction) => prefix + sign + whole.replace(/\B(?=(\d{3})+(?!\d))/g, ',') + (fraction || ''))},
      {id:'align', label:t('按分隔符對齊'), keywords:'align separator 对齐', option:{label:t('分隔符'), value:'='}, transform: (text, separator, tabSize) => align(text, separator, tabSize)},
      {id:'sort', label:t('按行排序'), keywords:'sort ascending descending 排序 去重', option:{label:t('排序方式'), choices:{ascending:t('升序'), descending:t('降序'), unique:t('升序及移除重複行'), numeric:t('按數值排序')}}, transform:sortLines},
      {id:'json', label:t('格式化 JSON'), keywords:'json format beautify 排版', transform: (text, _, tabSize) => formatJSON(text, tabSize)},
      {id:'xml', label:t('格式化 XML'), keywords:'xml format beautify 排版', transform: (text, _, tabSize) => formatXML(text, tabSize)},
      {id:'sql', label:t('格式化 SQL'), keywords:'sql format beautify 排版 dialect', option:{label:t('SQL 方言'), choices:{sql:t('通用 SQL'), mysql:'MySQL', postgresql:'PostgreSQL', sqlite:'SQLite', tsql:'SQL Server'}},
        transform: async (text, language, tabSize) => (await loadSQL()).format(text, {language, tabWidth:tabSize})},
      {id:'opencc', label:t('簡繁轉換（OpenCC）'), keywords:'opencc traditional simplified 简繁转换', option:{label:t('轉換方式'), choices:{s2t:t('簡體 → 繁體'), t2s:t('繁體 → 簡體'), s2hk:t('簡體 → 香港繁體'), s2tw:t('簡體 → 臺灣正體'), s2twp:t('簡體 → 臺灣正體及慣用詞')}}, transform:openCC},
    ];
  }

  window.asuTextTools = {createTools};
})();
