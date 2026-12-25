export const $ = (s) => document.querySelector(s),
  lab = $("#lab");
export const escapeText = (v) =>
  String(v)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
export const options = (values) =>
  values.map((v) => "<option>" + escapeText(v) + "</option>").join("");
export const select = (id, name, values) =>
  `<label>${name}<select id="${id}">${options(values)}</select></label>`;
export const field = (id, name, value, attrs = "") =>
  `<label>${name}<input id="${id}" value="${escapeText(value)}" ${attrs}></label>`;
export const bytes = (s) => new TextEncoder().encode(s).length;
export const frame = (args) =>
  "*" +
  args.length +
  "\r\n" +
  args.map((v) => "$" + bytes(v) + "\r\n" + v + "\r\n").join("");
export const flow = (items) =>
  '<div class="flow">' +
  items.map((i) => "<span>" + escapeText(i) + "</span>").join(" → ") +
  "</div>";
export const table = (head, rows) =>
  '<div class="scroll"><table><thead><tr>' +
  head.map((h) => "<th>" + escapeText(h) + "</th>").join("") +
  "</tr></thead><tbody>" +
  rows
    .map(
      (row) =>
        "<tr>" +
        row.map((v) => "<td>" + escapeText(v) + "</td>").join("") +
        "</tr>",
    )
    .join("") +
  "</tbody></table></div>";
