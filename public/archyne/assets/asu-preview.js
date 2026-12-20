export const previewOnly = new URLSearchParams(location.search).get('asu-preview') === '1';

let paletteLogos;

export function loadPaletteLogo(name, palette) {
  if (palette?.includes(name)) {
    paletteLogos ??= import('./asu-logos-palette.js').then(module => module.icons);
    return paletteLogos;
  }
}
