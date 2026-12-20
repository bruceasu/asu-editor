# Archyne embedded canvas
Vendored from the `archyne@1.8.0-alpha.1` npm release. The entry page restricts network requests, and the local AI model WASM binary and the demo/social assets are omitted. The diagram icon libraries and upstream license notices are preserved for diagram use.

The bundled entry imports `assets/asu-preview.js`. ASU Editor's hidden preview iframe passes `asu-preview=1`, which skips mounting the icon picker. The interactive palette looks up its default Logo icons in `assets/asu-logos-palette.js`, an extracted subset of the bundled Logo collection. Other icon lookups keep the upstream loader.
