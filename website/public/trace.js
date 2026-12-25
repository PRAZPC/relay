import { $, lab, select, flow, escapeText as esc } from "./common.js";
const { commit, files } = JSON.parse($("#functions").textContent);
const paths = [
  "Successful SET",
  "Conditional miss",
  "SET with expiration",
  "Insufficient memory",
  "Eviction required",
  "Persistence failure",
  "Memory only",
  "GET",
];
lab.tabIndex = 0;
lab.innerHTML = `<div class="controls">${select("path", "Execution path", paths)}${select("speed", "Seconds per step", ["3", "1", "5"])}</div><div class="controls" style="margin:14px 0"><button id="prev">Previous</button><button id="next" class="primary">Next step</button><button id="auto">Play</button><button id="first">Restart</button></div><div id="stage" aria-live="polite"></div>`;
const cli = "cmd/relay-cli/main",
  sdk = "pkg/relayclient/client",
  server = "internal/server/server",
  protocol = "internal/protocol/parser",
  engine = "internal/engine/engine",
  evict = "internal/engine/eviction",
  strings = "internal/engine/strings",
  aof = "internal/persistence/aof",
  memory = "internal/storage/memory",
  store = "internal/storage/storage";
let index = 0,
  timer,
  stages = [];
function init() {
  pause();
  index = 0;
  const p = $("#path").selectedIndex,
    get = p === 7,
    opt = p === 1 || p === 2,
    cmd = get
      ? "GET name"
      : "SET name Prazwal" + (p === 1 ? " NX" : p === 2 ? " EX 60" : "");
  let state =
    get || p === 1
      ? "name already exists"
      : p === 4
        ? "Budget full · eligible victim available"
        : "No name entry";
  stages = [];
  function add(file, fn, title, text, repr = cmd) {
    stages.push({ file: file + ".go", fn, title, text, repr, state });
  }
  add(
    cli,
    "runInteractive",
    "Read the prompt",
    "Scanner reads a line. strings.Fields separates whitespace-delimited tokens.",
  );
  add(
    cli,
    "runCommand",
    "Normalize the name",
    "Uppercase the first token and give this exchange a 30-second context.",
    JSON.stringify(cmd.split(" ")),
  );
  add(
    sdk,
    "Do",
    "Validate request",
    "Bound the count and byte sizes before acquiring the connection gate.",
  );
  add(
    sdk,
    "exchange",
    "Build an array",
    "Represent every argument as a non-null bulk string.",
  );
  const parts = cmd.split(" "),
    wire =
      "*" +
      parts.length +
      "\\r\\n" +
      parts.map((v) => "$" + v.length + "\\r\\n" + v + "\\r\\n").join("");
  add(
    protocol,
    "WriteArray",
    "Serialize frames",
    "Write the array header and encode each item.",
    wire,
  );
  add(
    sdk,
    "exchange",
    "Flush over TCP",
    "Flush buffered bytes before waiting for a reply. TCP can split the frame.",
    wire,
  );
  add(
    server,
    "handleConnection",
    "Receive a request",
    "Set the read deadline and delegate to readClientRequest.",
    wire,
  );
  add(
    protocol,
    "ParseNext",
    "Reconstruct the frame",
    "Consume exactly one bounded frame from the stream.",
    wire,
  );
  add(
    protocol,
    "CommandArgs",
    "Extract arguments",
    "Reject malformed arrays and null elements.",
    JSON.stringify(parts),
  );
  add(
    server,
    "handleConnection",
    "Check connection policy",
    "Confirm authentication and exclude subscription or transaction paths.",
  );
  add(
    server,
    "executeNodeRequest",
    "Check node policy",
    "Resolve cluster redirects and replica restrictions before dispatch.",
  );
  add(
    engine,
    "Execute",
    "Dispatch " + parts[0],
    get
      ? "Use the read lock for this lookup."
      : "Select the plain or option-aware handler by argument count.",
  );
  let reply = "+OK";
  if (get) {
    state = "Access counters updated · no AOF append";
    add(
      store,
      "Get",
      "Read the entry",
      "Check liveness, record access and return the value. The engine releases its read lock on return.",
    );
    reply = "$7\\r\\nPrazwal";
  } else {
    add(
      opt ? strings : engine,
      opt ? "setWithOptions" : "mutate",
      "Acquire exclusive lock",
      opt
        ? "Parse one condition and duration under the lock."
        : "Hold the lock through planning, logging and application.",
    );
    if (p === 1) {
      add(
        strings,
        "setWithOptions",
        "Condition fails",
        "NX sees an existing key. Return a null bulk without writing.",
      );
      reply = "$-1";
    } else {
      add(
        opt ? strings : evict,
        opt ? "commitStringWrite" : "setString",
        "Estimate growth",
        "Charge 75 bytes for a new entry. Subtract any prior charge.",
      );
      add(
        memory,
        opt ? "PlanStringWrites" : "PlanWrite",
        "Check capacity",
        "Pass final charges into planWrites. Reclaim expired keys under pressure.",
      );
      if (p === 3) {
        reply = "-ERR memory limit exceeded";
        add(
          memory,
          "planWrites",
          "Reject growth",
          "No eligible victims can free enough room. Skip append and apply.",
        );
      } else {
        if (p === 4)
          add(
            memory,
            "planWrites",
            "Choose victims",
            "Scan and sort eligible keys. Reserve victims without deleting them yet.",
          );
        const payload =
          p === 4
            ? "Tag 0 + value and victims"
            : opt
              ? "Tag 6 + absolute deadline and final values"
              : "36-byte request";
        if (p !== 6) {
          add(
            p === 4 ? evict : opt ? strings : "internal/engine/persistence",
            p === 4
              ? "encodeEvictionWrite"
              : opt
                ? "commitStringWrite"
                : "logMutation",
            "Prepare mutation",
            "Persist the decision so replay can restore it.",
            payload,
          );
          add(
            aof,
            "Append",
            "Allocate sequence",
            "Serialize the next record in append order.",
            payload,
          );
          add(
            aof,
            "recordHeader",
            "Build header",
            "Write magic, version, sequence, length and two CRC32 checksums.",
            payload + " + 25 B header",
          );
          state =
            p === 5
              ? "Append failed · live data unchanged · check recovery"
              : "Synced record · memory unchanged";
          add(
            aof,
            "writeRecord",
            p === 5 ? "Storage failure" : "Write and sync",
            p === 5
              ? "Attempt rollback. Further writes fail until restart."
              : "Wait for file sync before exposing the change.",
            payload,
          );
        }
        if (p === 5) reply = "-ERR persistence write failed";
        else {
          add(
            opt ? strings : evict,
            opt ? "applyStringWrite" : "applyEvictionWrite",
            "Apply mutation",
            "Delete selected victims and install the string.",
          );
          state =
            "name = Prazwal · " +
            (opt ? "absolute deadline" : p === 6 ? "memory only" : "synced");
          add(
            store,
            "set",
            "Update entry",
            "Invalidate watches, adjust bytes and increment version.",
          );
          add(
            store,
            "recordAccessLocked",
            "Track usage",
            "Advance last-used sequence and increment access count.",
          );
        }
      }
    }
    add(
      opt ? strings : engine,
      opt ? "setWithOptions" : "mutate",
      "Release the lock",
      "The deferred unlock runs as the handler returns.",
      reply,
    );
  }
  add(
    server,
    "writeFrame",
    "Encode response",
    "Select a protocol writer from the reply type. sendClientFrames flushes the result.",
    reply + "\\r\\n",
  );
  add(
    sdk,
    "Do",
    "Receive response",
    "Parse the reply and convert server errors into CommandError.",
    reply,
  );
  add(
    cli,
    reply.startsWith("-") ? "runInteractive" : "printResponse",
    "Display result",
    "Render the result for the user.",
    reply === "$-1" ? "(nil)" : get ? "Prazwal" : reply.slice(1),
  );
  show();
}
function show() {
  const s = stages[index],
    fn = files[s.file].find((f) => f.name === s.fn);
  $("#stage").innerHTML =
    `<progress value="${index + 1}" max="${stages.length}"></progress><small>Step ${index + 1} of ${stages.length}</small><div class="flow traceflow">${["relay-cli", "relayclient", "protocol", "server", "engine", "persistence", "storage"].map((pkg, i) => "<span " + (s.file.split("/")[1] === pkg ? 'aria-current="step"' : "") + ">" + ["CLI", "SDK", "Protocol", "Server", "Engine", "AOF", "Storage"][i] + "</span>").join("")}</div>${flow([s.fn])}<h3>${s.title}</h3>${s.text}<div class="result"><code>${esc(s.repr)}</code><small>${s.state}</small></div><a href="https://github.com/PRAZPC/relay/blob/${commit}/${s.file}#L${fn.line}">${s.file} · ${s.fn} ↗</a><pre>${esc(fn.code)}</pre>`;
  $("#prev").disabled = index === 0;
  $("#next").disabled = index === stages.length - 1;
  if ($("#next").disabled) pause();
}
function pause() {
  clearInterval(timer);
  timer = null;
  $("#auto").textContent = "Play";
}
$("#prev").onclick = () => {
  index--;
  show();
};
$("#next").onclick = () => {
  index++;
  show();
};
$("#first").onclick = $("#path").onchange = init;
$("#auto").onclick = () => {
  if (timer) return pause();
  if ($("#next").disabled) init();
  timer = setInterval(
    () => $("#next").click(),
    1000 * Number($("#speed").value),
  );
  $("#auto").textContent = "Pause";
};
$("#speed").onchange = pause;
lab.onkeydown = (e) => {
  if (
    !e.target.matches("select") &&
    ["ArrowLeft", "ArrowRight"].includes(e.key)
  ) {
    e.preventDefault();
    $(e.key === "ArrowRight" ? "#next" : "#prev").click();
  }
};
init();
