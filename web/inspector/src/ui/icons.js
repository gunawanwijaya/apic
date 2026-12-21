// @ts-check

import { lmn } from "lmnop/lmn";

/** @type {Record<string, readonly string[]>} */
const ICON_PATHS = {
  search: ["M7 12a5 5 0 1 0 0-10 5 5 0 0 0 0 10z", "M14 14l-3.2-3.2"],
  upload: ["M8 10V2.5", "M5 5.5L8 2.5l3 3", "M2.5 11v2.5h11V11"],
  copy: ["M5.5 5.5h7v8h-7z", "M3.5 10.5v-8h7"],
  close: ["M4 4l8 8", "M12 4l-8 8"],
  diff: ["M4.5 3v10", "M2.5 5h4", "M11.5 5v6", "M9.5 11h4"],
  alert: ["M8 2.2L14 13H2z", "M8 6.5v3.2", "M8 11.4h.01"],
  check: ["M3.2 8.4l3 3 6.6-6.8"],
  circleX: ["M8 14a6 6 0 1 0 0-12 6 6 0 0 0 0 12z", "M5.8 5.8l4.4 4.4", "M10.2 5.8l-4.4 4.4"],
  info: ["M8 14a6 6 0 1 0 0-12 6 6 0 0 0 0 12z", "M8 7v4", "M8 4.8h.01"],
  file: ["M4 2.5h5.5L12.5 5.5v8H4z", "M9.5 2.5v3h3"],
  bolt: ["M8.8 2L3.5 9h4l-.7 5L12.5 7h-4z"],
  trash: ["M3 4.5h10", "M6 4.5V3h4v1.5", "M4.5 4.5l.6 9h5.8l.6-9"],
  refresh: ["M13 8a5 5 0 1 1-1.5-3.5", "M13 2.5v3h-3"],
  monitor: ["M2 3h12v8H2z", "M5.5 13.5h5", "M8 11v2.5"],
  sun: [
    "M8 5a3 3 0 1 0 0 6 3 3 0 0 0 0-6z",
    "M8 1.5v1.4",
    "M8 13.1v1.4",
    "M1.5 8h1.4",
    "M13.1 8h1.4",
    "M3.4 3.4l1 1",
    "M11.6 11.6l1 1",
    "M12.6 3.4l-1 1",
    "M4.4 11.6l-1 1",
  ],
  moon: ["M12.8 9.8A5.2 5.2 0 1 1 6.2 3.2a4.1 4.1 0 0 0 6.6 6.6z"],
  chevronRight: ["M6 3.5L10.5 8 6 12.5"],
  chevronDown: ["M3.5 6L8 10.5 12.5 6"],
  arrowRight: ["M3 8h10", "M9 4l4 4-4 4"],
  arrowLeft: ["M13 8H3", "M7 4L3 8l4 4"],
  arrowUpRight: ["M5 11L11 5", "M6 5h5v5"],
  terminal: ["M2.5 3.5h11v9h-11z", "M5 6.5L7 8l-2 1.5", "M8.5 9.5h2.5"],
  layers: ["M8 2.4L13.5 5.4 8 8.4 2.5 5.4z", "M2.5 8.2L8 11.2l5.5-3", "M2.5 11L8 14l5.5-3"],
  webhook: [
    "M8 4.4a1.9 1.9 0 1 0 0-3.8 1.9 1.9 0 0 0 0 3.8z",
    "M4.2 13.5a1.9 1.9 0 1 0 0-3.8 1.9 1.9 0 0 0 0 3.8z",
    "M11.8 13.5a1.9 1.9 0 1 0 0-3.8 1.9 1.9 0 0 0 0 3.8z",
    "M7 4.2L4.9 9.8",
    "M9 4.2l2.1 5.6",
    "M6.1 11.6h3.8",
  ],
  braces: [
    "M6 2.8c-1.2 0-1.6.7-1.6 1.8v1.9c0 .9-.4 1.5-1.3 1.5.9 0 1.3.6 1.3 1.5v1.9c0 1.1.4 1.8 1.6 1.8",
    "M10 2.8c1.2 0 1.6.7 1.6 1.8v1.9c0 .9.4 1.5 1.3 1.5-.9 0-1.3.6-1.3 1.5v1.9c0 1.1-.4 1.8-1.6 1.8",
  ],
  lock: ["M3.5 7.5h9v6h-9z", "M5.5 7.5V5.3a2.5 2.5 0 0 1 5 0v2.2"],
  server: ["M2.5 3h11v4h-11z", "M2.5 9h11v4h-11z", "M4.8 5h.01", "M4.8 11h.01"],
  download: ["M8 2.5v7.5", "M5 7l3 3 3-3", "M2.5 11.5v2h11v-2"],
  arrows: ["M2.5 5.5h11", "M10.5 2.8L13.5 5.5l-3 2.7", "M13.5 10.5h-11", "M5.5 7.8L2.5 10.5l3 2.7"],
  union: ["M4 3.5v5a4 4 0 0 0 8 0v-5"],
  asterisk: ["M8 2.5v11", "M3.2 5.25l9.6 5.5", "M12.8 5.25l-9.6 5.5"],
  circle: ["M8 11a3 3 0 1 0 0-6 3 3 0 0 0 0 6z"],
  list: ["M5.5 4h8", "M5.5 8h8", "M5.5 12h8", "M2.8 4h.01", "M2.8 8h.01", "M2.8 12h.01"],
  brackets: ["M5.5 2.8H3.2v10.4h2.3", "M10.5 2.8h2.3v10.4h-2.3"],
  more: [
    "M3 8a.9.9 0 1 0 1.8 0 .9.9 0 1 0-1.8 0",
    "M7.1 8a.9.9 0 1 0 1.8 0 .9.9 0 1 0-1.8 0",
    "M11.2 8a.9.9 0 1 0 1.8 0 .9.9 0 1 0-1.8 0",
  ],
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
      fill: name === "more" ? "currentColor" : "none",
      stroke: name === "more" ? "none" : "currentColor",
      "stroke-width": "1.55",
      "stroke-linecap": "round",
      "stroke-linejoin": "round",
      "aria-hidden": "true",
      class: "ico",
    },
    paths.map((d) => lmn("path", { d })),
  );
}
