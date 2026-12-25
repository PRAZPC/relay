import { lab, $, field, table, options, escapeText as esc } from "./common.js";
import { cosine } from "./math.js";
lab.innerHTML = `<div class="controls"><label>Point<select id="point"></select></label>${field("x", "X", 1, 'type="number" min="-1" max="1" step=".01"')}${field("y", "Y", 0, 'type="number" min="-1" max="1" step=".01"')}${field("k", "Top k", 3, 'type="number" min="1" max="100"')}</div><svg style="width:100%;touch-action:none;max-height:400px" id="plot" viewBox="0 0 420 340" role="img" aria-label="Vectors from the origin. Exact coordinates and ranked results below."></svg><div class="controls">${field("member", "New point name", "clinic", 'maxlength="18"')}<button id="add">Add vector</button><button id="reset">Reset</button></div><div id="ranks"></div>`;
let points, drag;
const point = $("#point"),
  plot = $("#plot");
function show() {
  const k = +$("#k").value;
  const [q, ...rest] = [...points];
  const matches = rest
    .map(([n, v]) => [n, v, cosine(q[1], v)])
    .sort((a, b) => b[2] - a[2] || (a[0] < b[0] ? -1 : 1));
  plot.innerHTML =
    `<path d="M30 170H390M210 20V320" stroke="var(--muted)"/><g fill="currentColor" font-size="12"><text x="396" y="174">x</text><text x="216" y="16">y</text></g>` +
    [...points]
      .map(([name, [x, y]], i) => {
        const cx = 210 + 140 * x,
          cy = 170 - 140 * y,
          color = i ? "var(--accent)" : "var(--green)";
        return `<g fill="${color}"><path d="M210 170L${cx} ${cy}" stroke="${color}" stroke-width="${i ? 1.5 : 3}"/><circle data-name="${esc(name)}" cx="${cx}" cy="${cy}" r="${i ? 6 : 10}" style="cursor:grab"/><text font-size="11" pointer-events="none" x="${cx + 8}" y="${cy + (i ? -5 : 15)}">${esc(name)}</text></g>`;
      })
      .join("");
  $("#ranks").innerHTML =
    "Query · " +
    q[1].join(", ") +
    table(
      ["Top k", "Member", "Coordinates", "Cosine"],
      matches.map(([n, v, score], i) => [
        i < k ? i + 1 : "—",
        n,
        v.join(", "),
        score.toFixed(5),
      ]),
    );
}
function choose() {
  const [x, y] = points.get(point.value);
  $("#x").value = x;
  $("#y").value = y;
  show();
}
point.onchange = choose;
$("#reset").onclick = () => {
  points = new Map([
    ["Query", [1, 0]],
    ["doctor", [1, 0]],
    ["hospital", [0.9, 0.1]],
    ["nurse", [0.8, 0.2]],
    ["football", [0, 1]],
  ]);
  point.innerHTML = options([...points.keys()]);
  $("#k").value = 3;
  choose();
};
$("#add").onclick = () => {
  const n = $("#member").value.trim();
  if (!n || points.has(n)) {
    $("#ranks").textContent = "Supply a unique name.";
    return;
  }
  points.set(n, [0.45, Math.max(-1, 0.55 - (points.size - 5) * 0.12)]);
  point.innerHTML = options([...points.keys()]);
  point.value = n;
  choose();
};
lab.oninput = (e) => {
  if (!["x", "y", "k"].includes(e.target.id)) return;
  const v = [+$("#x").value, +$("#y").value];
  if (
    !v.some(Boolean) ||
    v.some((x) => Math.abs(x) > 1) ||
    !$("#k").checkValidity() ||
    !+$("#k").value
  ) {
    $("#ranks").textContent = "Use a nonzero point within ±1 and k from 1–100.";
    return;
  }
  points.set(point.value, v);
  show();
};
plot.onpointerdown = (e) => {
  drag = e.target.dataset.name;
  if (drag) {
    point.value = drag;
    plot.setPointerCapture(e.pointerId);
    choose();
  }
};
plot.onpointermove = (e) => {
  if (!drag) return;
  const p = new DOMPoint(e.clientX, e.clientY).matrixTransform(
    plot.getScreenCTM().inverse(),
  );
  const v = [p.x - 210, 170 - p.y].map((n) =>
    Math.max(-1, Math.min(1, +(n / 140).toFixed(2))),
  );
  if (v.some(Boolean)) {
    points.set(drag, v);
    choose();
  }
};
plot.onpointerup = plot.onpointercancel = () => {
  drag = null;
};
$("#reset").click();
