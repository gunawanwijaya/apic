// @ts-check

import { lmn } from "lmnop/lmn";

/** @type {Record<string, readonly string[]>} */
const ICON_PATHS = {
  search: ["M7 12a5 5 0 1 0 0-10 5 5 0 0 0 0 10z", "M14 14l-3.2-3.2"],
  upload: ["M8 10V2.5", "M5 5.5L8 2.5l3 3", "M2.5 11v2.5h11V11"],
  copy: ["M5.5 5.5h7v8h-7z", "M3.5 10.5v-8h7"],
  sliders: ["M2.5 4h11", "M2.5 8h11", "M2.5 12h11", "M5.5 2.5v3", "M10.5 6.5v3", "M6.5 10.5v3"],
  close: ["M4 4l8 8", "M12 4l-8 8"],
  diff: ["M4.5 3v10", "M2.5 5h4", "M11.5 5v6", "M9.5 11h4"],
  alert: ["M8 2.2L14 13H2z", "M8 6.5v3.2", "M8 11.4h.01"],
  check: ["M3.2 8.4l3 3 6.6-6.8"],
  file: ["M4 2.5h5.5L12.5 5.5v8H4z", "M9.5 2.5v3h3"],
  bolt: ["M8.8 2L3.5 9h4l-.7 5L12.5 7h-4z"],
  trash: ["M3 4.5h10", "M6 4.5V3h4v1.5", "M4.5 4.5l.6 9h5.8l.6-9"],
  refresh: ["M13 8a5 5 0 1 1-1.5-3.5", "M13 2.5v3h-3"],
};

/**
 * @param {string} name
 * @param {number} [size]
 */
export function icon(name, size = 15) {
  const paths = ICON_PATHS[name] || ICON_PATHS.file;
  return lmn(
    "svg",
    {
      viewBox: "0 0 16 16",
      width: String(size),
      height: String(size),
      fill: "none",
      stroke: "currentColor",
      "stroke-width": "1.55",
      "stroke-linecap": "round",
      "stroke-linejoin": "round",
      "aria-hidden": "true",
      class: "ico",
    },
    paths.map((d) => lmn("path", { d })),
  );
}
