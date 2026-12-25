import {
  lab,
  $,
  flow,
  select,
  field,
  table,
  escapeText as esc,
} from "./common.js";
import { cosine, costs } from "./math.js";
const paths = [
  "Exact cache hit",
  "Valid semantic hit",
  "Cache miss",
  "Expired answer",
  "Stale vector",
  "Cache unavailable",
  "Provider failure",
  "Excluded request",
];
const cases = [
  ["Public FAQ", "Where can I change my forgotten password?", 0.2, ""],
  [
    "Account mismatch",
    "Reset the password for account 17",
    0.1,
    "Account identifier differs",
  ],
  ["Quantity", "Reset two passwords", 0.11, "Quantity changed"],
  ["Negation", "Do not reset my password", 0.12, "Intent reversed"],
  [
    "Permissions",
    "Reset an administrator password",
    0.1,
    "Elevated scope required",
  ],
  [
    "Stale knowledge",
    "How do I reset my password after the policy change?",
    0.12,
    "Knowledge version changed",
  ],
  [
    "Time sensitive",
    "When does my reset link expire today?",
    0.14,
    "Answer depends on current time",
  ],
  [
    "Personalized",
    "Which email receives my reset link?",
    0.15,
    "Personal data required",
  ],
  ["Unrelated", "Where is my order?", 4, ""],
];
const specs = [
  "Requests / day",
  "Input tokens / request",
  "Output tokens / request",
  "Input $ / million tokens",
  "Output $ / million tokens",
  "Exact hits %",
  "Semantic hits % of remaining",
  "Embedding $ / 1k lookups",
  "Cache $ / month",
  "Model ms",
  "Lookup ms",
];
lab.innerHTML =
  select("route", "Proposed request flow", paths) +
  '<div id="routeview"></div><h3>Semantic cache demonstration</h3>' +
  select(
    "case",
    "Synthetic test case",
    cases.map((c) => c[0]),
  ) +
  field(
    "threshold",
    "Cosine threshold",
    0.95,
    'type="range" min="0" max="1" step=".001"',
  ) +
  '<div id="verdict" aria-live="polite"></div><h3>Hypothetical cost calculator</h3><p>Illustrative prices and latencies, independent of the single prompt example. No measured Relay performance.</p><div class="controls">' +
  specs
    .map((s, i) =>
      field(
        "v" + i,
        s,
        [10000, 500, 200, 2, 8, 25, 40, 0.02, 30, 1200, 8][i],
        'type="number" min="0" step="any" ' +
          ([5, 6].includes(i) ? 'max="100"' : ""),
      ),
    )
    .join("") +
  '</div><div id="totals" aria-live="polite"></div><small>30 days. Exact hits first. Each remaining request pays one embedding lookup. Semantic hits apply only to that remainder. Inference = forwarded requests × token cost. All requests pay lookup latency, misses add model latency. Monthly net savings subtract embedding and fixed infrastructure costs. No retries or other expenses modeled.</small>';
function render() {
  const i = $("#route").selectedIndex;
  const nodes = [
    "Client application",
    "HTTP API gateway",
    "Authentication",
    "Tenant isolation",
    "Rate limiter",
    "Eligibility checks",
  ];
  if (i !== 7) nodes.push("Exact lookup");
  if ([1, 2, 4, 6].includes(i))
    nodes.push("Embedding model", "Relay vector index", "Semantic search");
  if (i !== 7 && i !== 5) nodes.push("Response validation");
  if (i >= 2)
    nodes.push(
      "Provider router",
      i === 6 ? "Hosted model fails" : "Hosted model",
      ...(i === 6 ? ["Approved local model fallback"] : []),
    );
  if (i >= 2 && i !== 7 && i !== 5) nodes.push("Relay response storage");
  nodes.push("Monitoring and metrics", "Client response");
  $("#routeview").innerHTML =
    flow(nodes) +
    "<p>" +
    [
      "Return scoped fresh bytes.",
      "Verify the nearest answer before reuse.",
      "No acceptable candidate. Generate and store.",
      "Discard expired data and refresh.",
      "Remove the dangling member and generate.",
      "Bypass reads and writes while unavailable.",
      "Fallback requires policy approval. Otherwise return an error.",
      "Forward without storing private output.",
    ][i] +
    "</p>";
  const [, prompt, y, reason] = cases[$("#case").selectedIndex],
    score = cosine([1, 0], [1, y]),
    threshold = +$("#threshold").value,
    hit = !reason && score >= threshold;
  $("#verdict").innerHTML =
    `<div class="result">Original · How do I reset my password? <code>[1, 0]</code><br>New · ${esc(prompt)} <code>[1, ${y}]</code><p>Cosine ${score.toFixed(4)} · threshold ${threshold}</p>Candidate · Use Forgot password on the sign-in page.<p><strong>${hit ? "Accept" : "Reject"}</strong> · ${reason || (hit ? "Same approved public intent and fresh scope" : "Below threshold")}</p><small>Simulated · ${hit ? "8 ms · $0 provider cost" : "1208 ms · $0.0026 provider cost"}</small></div>`;
  const fields = [...document.querySelectorAll("#lab input[type=number]")];
  if (fields.some((f) => !f.value || !f.checkValidity())) {
    $("#totals").textContent =
      "Enter nonnegative values and rates no higher than 100%.";
    return;
  }
  const v = costs(fields.map((f) => +f.value));
  $("#totals").innerHTML = table(
    ["Estimate", "Value"],
    [
      ["Cached / day", v.hits.toFixed(2)],
      ["Forwarded / day", v.forward.toFixed(2)],
      ["Inference / day", "$" + v.inference.toFixed(2)],
      ["Average latency", v.latency.toFixed(2) + " ms"],
      ["Monthly model only", "$" + (30 * v.base).toFixed(2)],
      ["Monthly with cache", "$" + (30 * v.total).toFixed(2)],
      ["Monthly net savings", "$" + (30 * v.saving).toFixed(2)],
    ],
  );
}
lab.oninput = render;
render();
