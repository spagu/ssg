// Inline sizing of the images of a campaign (#488). Mail clients drop <style>
// or single properties such as max-width; an image then shows at its own size
// and one wide photo makes the whole mail wider than a phone. So every content
// image carries the sizing itself — an attribute and an inline style that each
// fill the column on their own — and the author's own width/height are removed
// so a client that drops styles cannot stretch it out of proportion. One place
// for Markdown and HTML bodies alike: it works on the sanitized tree.
//
// An image the author sized small (explicit width up to SMALL_IMAGE_PX: a
// logo, a portrait, a signature) keeps its fixed size. 300 px fits a 360 px
// phone with the frame's gutters.

import type { HtmlNode } from "./sanitize";

export const SMALL_IMAGE_PX = 300;

const FLUID_STYLE = "display:block;width:100%;max-width:100%;height:auto;border:0;";
const SMALL_STYLE = "max-width:100%;height:auto;border:0;";
const SIZING = new Set(["width", "height", "style"]);

type Attrs = [string, string][];

const attrOf = (attrs: Attrs, name: string): string | null => attrs.find(([k]) => k === name)?.[1] ?? null;

// sizedAttrs returns the attributes of one image with the sizing applied.
function sizedAttrs(attrs: Attrs): Attrs {
  const width = Number(attrOf(attrs, "width"));
  if (width > 0 && width <= SMALL_IMAGE_PX) return [...attrs.filter(([k]) => k !== "style"), ["style", SMALL_STYLE]];
  return [...attrs.filter(([k]) => !SIZING.has(k)), ["width", "100%"], ["style", FLUID_STYLE]];
}

// fluidImages returns the tree with every <img> sized as above; the input is
// not changed.
export function fluidImages(nodes: HtmlNode[]): HtmlNode[] {
  return nodes.map((n) => {
    if (n.type !== "el") return n;
    return { ...n, attrs: n.tag === "img" ? sizedAttrs(n.attrs) : n.attrs, children: fluidImages(n.children) };
  });
}

// phoneSafe reads the sizing back, for the pre-send image check
// (image-check.ts): does an image of the rendered mail have a width a phone
// can take — width:100% or width="100%", or a fixed width up to SMALL_IMAGE_PX?
// max-width and min-width do not count. An inline style wins over the attribute,
// as in a browser.
const STYLE_WIDTH = /(?:^|[;\s])width\s*:\s*(\d+(?:\.\d+)?)(px|%)/i;

export function phoneSafe(attrs: Attrs): boolean {
  const fromStyle = STYLE_WIDTH.exec(attrOf(attrs, "style") ?? "");
  if (fromStyle) return fromStyle[2] === "%" ? Number(fromStyle[1]) === 100 : Number(fromStyle[1]) <= SMALL_IMAGE_PX;
  const attr = attrOf(attrs, "width") ?? "";
  if (attr === "100%") return true;
  const px = /^\d{1,4}$/.test(attr) ? Number(attr) : 0;
  return px > 0 && px <= SMALL_IMAGE_PX;
}
