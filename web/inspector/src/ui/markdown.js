// @ts-check

import { lmn } from "lmnop/lmn";

const INLINE_MD_RE = /`([^`\n]+)`|\[([^\]\n]+)\]\(([^)\s]+)\)|\*\*([^*\n]+)\*\*|\*([^*\n]+)\*/g;

/**
 * Strip inline Markdown markers into clean single-line plain text (for Explorer subtitles/tooltips).
 * @param {string} text
 * @returns {string}
 */
export function stripInlineMd(text) {
  if (!text) return "";
  return String(text)
    .replace(INLINE_MD_RE, (_m, code, linkLabel, _url, bold, italic) => {
      if (code !== undefined) return code;
      if (linkLabel !== undefined) return linkLabel;
      if (bold !== undefined) return bold;
      if (italic !== undefined) return italic;
      return "";
    })
    .replace(/\s+/g, " ")
    .trim();
}

/**
 * Render safe inline Markdown (`code`, **bold**, *italic*, and [label](url)) as DOM nodes.
 * Only http(s) URLs become external links; relative doc paths render as clean titled labels.
 * @param {string} text
 * @returns {DocumentFragment}
 */
export function renderInlineMd(text) {
  const frag = document.createDocumentFragment();
  if (!text) return frag;
  const src = String(text);
  INLINE_MD_RE.lastIndex = 0;
  let last = 0;
  let m = INLINE_MD_RE.exec(src);
  while (m !== null) {
    if (m.index > last) {
      frag.appendChild(document.createTextNode(src.slice(last, m.index)));
    }
    const [, code, linkLabel, linkUrl, bold, italic] = m;
    if (code !== undefined) {
      frag.appendChild(lmn("code", { class: "md-code mono" }, code));
    } else if (linkLabel !== undefined && linkUrl !== undefined) {
      if (/^https?:\/\//i.test(linkUrl)) {
        frag.appendChild(
          lmn(
            "a",
            {
              class: "md-link",
              href: linkUrl,
              target: "_blank",
              rel: "noopener noreferrer",
            },
            linkLabel,
          ),
        );
      } else {
        frag.appendChild(lmn("span", { class: "md-ref", title: linkUrl }, linkLabel));
      }
    } else if (bold !== undefined) {
      frag.appendChild(lmn("strong", {}, bold));
    } else if (italic !== undefined) {
      frag.appendChild(lmn("em", {}, italic));
    }
    last = m.index + m[0].length;
    m = INLINE_MD_RE.exec(src);
  }
  if (last < src.length) {
    frag.appendChild(document.createTextNode(src.slice(last)));
  }
  return frag;
}
