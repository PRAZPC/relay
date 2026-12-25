import {
  lab,
  $,
  bytes,
  frame,
  field,
  escapeText as esc,
  table,
} from "./common.js";
lab.innerHTML =
  field("wire", "Command", "SET name Prazwal", 'maxlength="512"') +
  '<div id="encoded"></div>';
$("#wire").oninput = () => {
  const args = $("#wire").value.trim().split(/\s+/).filter(Boolean);
  if (!args.length) {
    $("#encoded").textContent = "Enter a command";
    return;
  }
  args[0] = args[0].toUpperCase();
  const s = frame(args);
  const hex = [...new TextEncoder().encode(s)]
    .map((b) => b.toString(16).padStart(2, "0"))
    .join(" ");
  $("#encoded").innerHTML =
    `<p>${args.length} arguments · ${bytes(s)} bytes total</p><strong>Text</strong><div class="result">${s
      .split("\r\n")
      .slice(0, -1)
      .map(
        (v, i) =>
          (i === 0 || i % 2
            ? '<b class="keyword">' +
              v[0] +
              '</b><span class="number">' +
              v.slice(1) +
              "</span>"
            : esc(v)) + '<span class="optional">\\r\\n</span>',
      )
      .join(
        "",
      )}</div><small>* array count · $ bulk byte length · CRLF delimiter</small><strong>Hex</strong><div class="result"><code>${hex}</code></div>${table(
      ["Decoded argument", "UTF-8 bytes"],
      args.map((a) => [a, bytes(a)]),
    )}`;
};
$("#wire").oninput();
