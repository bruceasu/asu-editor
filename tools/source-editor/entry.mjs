import {EditorView, basicSetup} from 'codemirror';
import {Compartment, EditorState} from '@codemirror/state';
import {redo, undo} from '@codemirror/commands';
import {HighlightStyle, syntaxHighlighting} from '@codemirror/language';
import {openSearchPanel, SearchQuery, setSearchQuery} from '@codemirror/search';
import {tags} from '@lezer/highlight';
import {cpp} from '@codemirror/lang-cpp';
import {java} from '@codemirror/lang-java';
import {javascript} from '@codemirror/lang-javascript';
import {python} from '@codemirror/lang-python';
import {sql} from '@codemirror/lang-sql';

const languages = new Map([
  ['cpp', cpp], ['java', java], ['javascript', javascript],
  ['typescript', () => javascript({typescript:true})], ['jsx', () => javascript({jsx:true})],
  ['tsx', () => javascript({typescript:true, jsx:true})], ['python', python], ['sql', sql],
]);
const theme = EditorView.theme({
  '&': {height:'100%', color:'var(--text)', backgroundColor:'var(--bg)'},
  '.cm-content': {padding:'12px 0'},
  '.cm-line': {padding:'0 10px'},
  '.cm-gutters': {backgroundColor:'var(--nav)', color:'var(--muted)', borderColor:'var(--line)'},
  '.cm-activeLine, .cm-activeLineGutter': {backgroundColor:'var(--nav2)'},
  '.cm-cursor': {borderLeftColor:'var(--text)'},
  '.cm-selectionBackground, &.cm-focused .cm-selectionBackground': {backgroundColor:'color-mix(in srgb, var(--accent) 26%, transparent)'},
  '.cm-panels': {backgroundColor:'var(--panel)', color:'var(--text)', borderColor:'var(--line)'},
  '.cm-panels input, .cm-panels button': {backgroundColor:'var(--nav)', color:'var(--text)', border:'1px solid var(--line)'},
});
const highlighting = syntaxHighlighting(HighlightStyle.define([
  {tag:[tags.keyword, tags.operatorKeyword, tags.modifier], color:'var(--source-keyword)'},
  {tag:[tags.string, tags.character, tags.regexp], color:'var(--source-string)'},
  {tag:[tags.number, tags.bool, tags.null], color:'var(--source-literal)'},
  {tag:[tags.comment, tags.docComment], color:'var(--muted)', fontStyle:'italic'},
  {tag:[tags.typeName, tags.className, tags.tagName], color:'var(--accent)'},
]));

export function mount(parent, changed, {phrases, contentLabel}) {
  const languageMode = new Compartment();
  const syntax = language => languages.get(language)?.() || [];
  function state(text, language) {
    return EditorState.create({doc:text, extensions:[
      basicSetup, EditorView.lineWrapping, theme, highlighting,
      EditorState.readOnly.of(false), languageMode.of(syntax(language)),
      EditorState.phrases.of(phrases),
      EditorView.contentAttributes.of({'aria-label':contentLabel}),
      EditorView.updateListener.of(update => { if (update.docChanged) changed(); }),
    ]});
  }
  const view = new EditorView({state:state('', ''), parent});
  return {view, state, setLanguage:language => view.dispatch({effects:languageMode.reconfigure(syntax(language))}),
    undo:() => undo(view), redo:() => redo(view), search(text) {
    openSearchPanel(view);
    if (text) view.dispatch({effects:setSearchQuery.of(new SearchQuery({search:text}))});
  }};
}
