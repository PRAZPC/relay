import { lab, $, table, frame, bytes, flow } from "./common.js";
const steps = [
  "Start with empty memory",
  "Open and lock file",
  "Check RELA, v2 and header checksum",
  "Check consecutive sequence and payload length",
  "Verify payload checksum",
  "Apply validated records in order",
  "Publish recovered dataset",
];
lab.innerHTML =
  table(
    ["Field", "Bytes", "Contents"],
    [
      ["Magic", 4, "RELA"],
      ["Version", 1, 2],
      ["Sequence", 8, "1 on first append"],
      ["Length", 4, 36],
      ["Header CRC32", 4, "First 17 bytes"],
      ["Payload CRC32", 4, "Command bytes"],
      ["Payload", 36, "Framed SET name Prazwal"],
    ],
  ) +
  `<h3>Simulated log</h3><p>Calculated sizes for ordinary records. Snapshot sizes vary.</p><div class="controls"><button id="append" class="primary"></button><button id="compact">COMPACT</button><button id="replay">Replay</button><button id="restart">Reset</button></div><div id="display" aria-live="polite"></div>`;
let count = 0,
  snapshot = 0,
  step = -1;
function show() {
  const rows = [];
  let size = 0;
  if (snapshot) rows.push(["Snapshot", "score = " + snapshot * 10, "variable"]);
  for (let i = snapshot + 1; i <= count; i++) {
    const cmd = "SET score " + i * 10,
      n = 25 + bytes(frame(cmd.split(" ")));
    size += n;
    rows.push(["Append", cmd, n + " B"]);
  }
  $("#append").disabled = count === 5 || step >= 0;
  $("#append").textContent =
    count === 5 ? "All five writes logged" : "SET score " + (count + 1) * 10;
  $("#compact").disabled = !count || snapshot === count || step >= 0;
  $("#replay").disabled = !count;
  $("#replay").textContent =
    step === -1 ? "Replay" : step === 6 ? "Finish" : "Next step";
  $("#display").innerHTML =
    table(["Disk", "State", "Size"], rows) +
    `<p>${size} bytes of appends ${snapshot ? "after checkpoint" : ""}</p>${step >= 0 ? flow(steps.slice(0, step + 1)) : ""}<strong>Memory · ${count && (step === -1 || step === 6) ? "score = " + count * 10 : step === 5 ? rows.map((r) => r[1]).join(" → ") : "empty"}</strong>`;
}
$("#append").onclick = () => {
  count++;
  show();
};
$("#compact").onclick = () => {
  snapshot = count;
  show();
};
$("#replay").onclick = () => {
  step = step === 6 ? -1 : step + 1;
  show();
};
$("#restart").onclick = () => {
  count = snapshot = 0;
  step = -1;
  show();
};
show();
