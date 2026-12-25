export function cosine(a, b) {
  return Math.min(
    1,
    Math.max(
      -1,
      (a[0] * b[0] + a[1] * b[1]) / (Math.hypot(...a) * Math.hypot(...b)),
    ),
  );
}
export function costs([r, i, o, pi, po, x, s, e, f, m, l]) {
  const exact = (r * x) / 100,
    lookups = r - exact,
    semantic = (lookups * s) / 100,
    hits = exact + semantic,
    forward = lookups - semantic;
  const rate = (i * pi + o * po) / 1e6,
    inference = forward * rate,
    base = r * rate,
    total = inference + (lookups * e) / 1000 + f / 30;
  return {
    hits,
    forward,
    inference,
    base,
    total,
    saving: base - total,
    latency: r ? l + (m * forward) / r : 0,
  };
}
export function victims(rows, target, size, limit, policy) {
  const old = rows.find((r) => r.key === target)?.size || 0;
  const used = rows.reduce((s, r) => s + r.size, 0);
  if (size <= old || used - old + size <= limit) return [];
  if (used > limit || size > limit || policy === "noeviction") return null;
  const choices = rows
    .filter(
      (r) => r.key !== target && (!policy.startsWith("volatile") || r.deadline),
    )
    .sort(
      (a, b) =>
        (policy.endsWith("lfu") ? a.freq - b.freq : 0) || a.last - b.last,
    );
  let need = used - old + size - limit;
  for (let i = 0; i < choices.length; i++) {
    need -= choices[i].size;
    if (need <= 0) return choices.slice(0, i + 1);
  }
  return null;
}
