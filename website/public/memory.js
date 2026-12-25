import { lab, $, table, select, field, bytes } from "./common.js";
import { victims } from "./math.js";
lab.innerHTML = `<div class="controls">${field("key", "Key", "name")}${field("value", "Value", "Prazwal")}${select("type", "Data type", ["String", "List", "Set", "Hash", "Sorted set", "Vector"])}${field("limit", "Limit in bytes", 225, 'type="number" min="1"')}${select("policy", "Policy", ["allkeys-lru", "allkeys-lfu", "volatile-lru", "volatile-lfu", "noeviction"])}${field("ttl", "TTL seconds · 0 clears", 0, 'type="number" min="0"')}</div><p id="estimate"></p><div class="controls"><button id="add" class="primary">Write key</button><button id="touch">Access</button><button id="expire">Set expiration</button><button id="tick">Advance 10s</button><button id="pressure">Add pressure</button><button id="reset">Reset</button></div><div class="result" id="decision" aria-live="polite"></div><div id="entries"></div>`;
let rows = [],
  seq = 0,
  now = 0;
function charge() {
  const v = $("#value").value,
    items = v.trim().split(/\s+/),
    [a, b] = items;
  const extra = [
    bytes(v),
    16 + bytes(v),
    32 + bytes(v),
    items.length === 2 ? 48 + bytes(a + b) : NaN,
    items.length === 2 && Number.isFinite(+b) ? 40 + bytes(a) : NaN,
    items.length > 1 &&
    items.slice(1).every((n) => Number.isFinite(+n)) &&
    items.slice(1).some((n) => +n !== 0)
      ? 56 + bytes(a) + 8 * (items.length - 1)
      : NaN,
  ][$("#type").selectedIndex];
  return 64 + bytes($("#key").value) + extra;
}
function show(note) {
  const policy = $("#policy").value,
    key = $("#key").value;
  $("#estimate").textContent = Number.isFinite(charge())
    ? "64 B overhead + " +
      bytes(key) +
      " B key + " +
      (charge() - 64 - bytes(key)) +
      " B payload = " +
      charge() +
      " B"
    : "Check the input format for this type.";
  if (note) $("#decision").textContent = note;
  $("#entries").innerHTML =
    `<p>Clock · ${now}s · ${rows.reduce((n, r) => n + r.size, 0)} / ${+$("#limit").value} B</p>` +
    table(
      [
        "Key",
        "Type",
        "Bytes",
        "Uses",
        "Last",
        "Deadline",
        "Eligible for current write",
      ],
      rows.map((r) => [
        r.key,
        r.type,
        r.size,
        r.freq,
        r.last,
        r.deadline ? r.deadline + "s" : "—",
        r.key !== key &&
        policy !== "noeviction" &&
        (!policy.startsWith("volatile") || r.deadline)
          ? "Yes"
          : "No",
      ]),
    );
}
lab.oninput = () => show();
lab.onclick = (e) => {
  if (!e.target.matches("button")) return;
  const id = e.target.id;
  if (id === "reset") {
    rows = [];
    seq = now = 0;
    return show("Try Write key, then Add pressure three times.");
  }
  if (id === "tick") {
    now += 10;
    rows = rows.filter((r) => !r.deadline || r.deadline > now);
    return show("Removed overdue entries.");
  }
  const pressure = id === "pressure",
    key = pressure ? "pressure" + (seq + 1) : $("#key").value;
  const size = pressure ? 75 : charge(),
    limit = +$("#limit").value,
    ttl = +$("#ttl").value,
    policy = $("#policy").value;
  const old = rows.find((r) => r.key === key);
  if (
    !key ||
    !Number.isSafeInteger(limit) ||
    limit < 1 ||
    !Number.isSafeInteger(ttl) ||
    ttl < 0
  )
    return show("Check key, byte limit and TTL.");
  const deadline = ttl ? now + ttl : 0;
  if (id === "touch" || id === "expire") {
    if (!old) return show("Enter a stored key first.");
    if (id === "expire") old.deadline = deadline;
    else {
      old.freq++;
      old.last = ++seq;
    }
    return show("Updated " + key);
  }
  if (!Number.isFinite(size)) return show("Invalid value for this type.");
  const gone = victims(rows, key, size, limit, policy);
  if (!gone)
    return show(
      "Rejected. The limit or eligible bytes cannot cover growth. Live keys are unchanged.",
    );
  rows = rows.filter((r) => r !== old && !gone.includes(r));
  rows.push({
    key,
    size,
    type: pressure ? "String" : $("#type").value,
    freq: (old?.freq || 0) + 1,
    last: ++seq,
    deadline,
  });
  show(
    gone.length
      ? "Evicted " +
          gone
            .map((r) => r.key + " (" + r.freq + " uses, last #" + r.last + ")")
            .join(", ") +
          " by " +
          policy +
          " · " +
          (policy.endsWith("lfu")
            ? "fewest uses, then oldest access"
            : "oldest access first") +
          "."
      : "Stored " + key + " without eviction.",
  );
};
$("#reset").click();
