type Row = [
  syntax: string,
  summary: string,
  returns: string,
  example: string,
  expected: string,
  cost: string,
  error?: string,
];
const groups: Record<string, Row[]> = {
  Connection: [
    [
      "PING [message]",
      "Check the connection or echo one argument.",
      "Simple PONG or bulk echo",
      "PING",
      "PONG",
      "1",
    ],
    [
      "QUIT",
      "Reply once and close this connection.",
      "Simple OK",
      "QUIT",
      "OK",
      "connection cleanup",
    ],
    [
      "AUTH password",
      "Authenticate this connection and clear watches. A wrong password revokes access.",
      "Simple OK when configured",
      "AUTH example",
      "ERR authentication is disabled",
      "password bytes",
      "WRONGPASS for a bad secret. Never paste a real credential into a shared session.",
    ],
  ],
  String: [
    [
      "SET key value [NX|XX] [EX seconds|PX milliseconds]",
      "Store a string value under a key.",
      "Simple OK or null bulk on a failed condition",
      "SET name Prazwal",
      "OK",
      "1",
      "Unknown options, multiple conditions and nonpositive durations fail.",
    ],
    [
      "GET key",
      "Read a string without changing its deadline.",
      "Bulk value or null",
      "SET name Prazwal;GET name",
      "Prazwal",
      "1",
      "A collection returns ERR wrong type.",
    ],
    [
      "MSET key value [key value ...]",
      "Replace multiple keys atomically. The last value for a repeated key wins.",
      "Simple OK",
      "MSET a red b blue",
      "OK",
      "m",
      "Supply complete pairs.",
    ],
    [
      "MGET key [key ...]",
      "Read strings in argument order, including repeated keys.",
      "Array with nulls for missing keys and other types",
      "SET a red;MGET a b",
      '["red",null]',
      "m",
    ],
    [
      "APPEND key value",
      "Concatenate bytes, starting with an empty string on a miss.",
      "Integer byte length",
      "SET a go;APPEND a pher",
      "6",
      "result bytes",
      "The result must fit an 8 MiB bulk string.",
    ],
    [
      "STRLEN key",
      "Count string bytes, including UTF-8 multibyte sequences.",
      "Integer or zero on a miss",
      "SET a café;STRLEN a",
      "5",
      "1",
    ],
    ...["INCR", "DECR"].map((n, i): Row => [
      n + " key",
      (i ? "Subtract one from" : "Add one to") +
        " a signed 64-bit integer. Missing counters start at zero.",
      "Integer after update",
      n + " visits",
      i ? "-1" : "1",
      "input bytes",
      "Overflow or a non-integer value fails without a change.",
    ]),
  ],
  Keys: [
    [
      "DEL key [key ...]",
      "Remove live keys and their deadlines.",
      "Integer removed",
      "SET a red;DEL a b",
      "1",
      "m",
    ],
    [
      "EXISTS key [key ...]",
      "Count live arguments, including duplicates.",
      "Integer count",
      "SET a red;EXISTS a a",
      "2",
      "m",
    ],
    [
      "TYPE key",
      "Inspect the stored type.",
      "Simple string, list, hash, set, zset, vector or none",
      "TYPE absent",
      "none",
      "1",
    ],
  ],
  Expiration: [
    ...["EXPIRE", "PEXPIRE", "TTL", "PTTL"].map((n, i): Row => {
      const unit = i % 2 ? "milliseconds" : "seconds";
      return i < 2
        ? [
            n + " key " + unit,
            "Set a deadline in " +
              unit +
              ". Zero or negative deletes immediately.",
            "Integer 1 on change or 0 on miss",
            "SET a red;" + n + " a 6000",
            "1",
            "log t",
            "Invalid signed integers and overflowing deadlines fail.",
          ]
        : [
            n + " key",
            "Read remaining whole " + unit + ", rounded down.",
            "Integer, −1 for persistent or −2 for missing",
            "SET a red;" + n + " a",
            "-1",
            "1",
          ];
    }),
    [
      "PERSIST key",
      "Remove a deadline from a live key.",
      "Integer 1 if cleared, otherwise 0",
      "SET a red EX 60;PERSIST a",
      "1",
      "log t",
    ],
  ],
  List: [
    ...["LPUSH", "RPUSH"].map((n, i): Row => [
      n + " key value [value ...]",
      "Push values to the " +
        (i
          ? "tail in input order."
          : "head one by one, reversing input order."),
      "Integer new length",
      n + " q a b",
      "2",
      "n + m",
    ]),
    ...["LPOP", "RPOP"].map((n, i): Row => [
      n + " key [count]",
      "Remove from the " +
        (i ? "right" : "left") +
        " end. A count requests up to that many items.",
      "Bulk or null, array with count",
      "RPUSH q a b;" + n + " q",
      i ? "b" : "a",
      "n",
      "Count must be a nonnegative integer.",
    ]),
    [
      "LLEN key",
      "Count list elements.",
      "Integer or zero on a miss",
      "RPUSH q a b;LLEN q",
      "2",
      "1",
    ],
    [
      "LRANGE key start stop",
      "Slice a list by inclusive zero-based positions. Negative indices count from the end.",
      "Array in list order",
      "RPUSH q a b;LRANGE q 0 -1",
      '["a","b"]',
      "returned elements",
      "Use integer indices.",
    ],
  ],
  Set: [
    [
      "SADD key member [member ...]",
      "Insert unique members. Repeated members count once.",
      "Integer newly added",
      "SADD tags go go db",
      "2",
      "n + m",
    ],
    [
      "SREM key member [member ...]",
      "Delete matching members, ignoring misses.",
      "Integer removed",
      "SADD tags go db;SREM tags go",
      "1",
      "n + m",
    ],
    [
      "SMEMBERS key",
      "List every member in byte order.",
      "Array of bulk strings",
      "SADD tags go db;SMEMBERS tags",
      '["db","go"]',
      "n log n",
    ],
    [
      "SISMEMBER key member",
      "Check exact membership.",
      "Integer 1 or 0",
      "SADD tags go;SISMEMBER tags go",
      "1",
      "1",
    ],
    [
      "SCARD key",
      "Count unique members.",
      "Integer size",
      "SADD tags go;SCARD tags",
      "1",
      "1",
    ],
  ],
  Hash: [
    [
      "HSET key field value [field value ...]",
      "Create or replace fields in one hash.",
      "Integer newly added fields",
      "HSET user name Ada",
      "1",
      "n + m",
      "Each field needs a value.",
    ],
    [
      "HGET key field",
      "Read one field.",
      "Bulk value or null",
      "HSET user name Ada;HGET user name",
      "Ada",
      "1",
    ],
    [
      "HMGET key field [field ...]",
      "Read fields in request order.",
      "Array with nulls for misses",
      "HSET user name Ada;HMGET user name age",
      '["Ada",null]',
      "m",
    ],
    [
      "HGETALL key",
      "Read alternating fields and values sorted by field.",
      "Flat bulk array",
      "HSET user name Ada;HGETALL user",
      '["name","Ada"]',
      "n log n",
    ],
    [
      "HDEL key field [field ...]",
      "Remove fields, ignoring missing names.",
      "Integer removed",
      "HSET user name Ada;HDEL user name",
      "1",
      "n + m",
    ],
    [
      "HEXISTS key field",
      "Check whether a field exists.",
      "Integer 1 or 0",
      "HSET user name Ada;HEXISTS user name",
      "1",
      "1",
    ],
    [
      "HLEN key",
      "Count fields.",
      "Integer size",
      "HSET user name Ada;HLEN user",
      "1",
      "1",
    ],
  ],
  "Sorted set": [
    [
      "ZADD key score member [score member ...]",
      "Insert or rescore members. Updating a score does not add a member.",
      "Integer added",
      "ZADD board 10 Ada",
      "1",
      "n + m",
      "Scores must be finite numbers.",
    ],
    [
      "ZREM key member [member ...]",
      "Remove scored members.",
      "Integer removed",
      "ZADD board 10 Ada;ZREM board Ada",
      "1",
      "n + m",
    ],
    [
      "ZSCORE key member",
      "Look up a score without ranking.",
      "Bulk decimal or null",
      "ZADD board 10 Ada;ZSCORE board Ada",
      "10",
      "1",
    ],
    [
      "ZRANK key member",
      "Count lower scores and earlier names at equal score.",
      "Zero-based integer or null bulk",
      "ZADD board 10 Ada;ZRANK board Ada",
      "0",
      "n",
    ],
    [
      "ZRANGE key start stop [WITHSCORES]",
      "Read an inclusive ascending range. Use −1 for the last member. WITHSCORES interleaves scores.",
      "Bulk array",
      "ZADD board 10 Ada;ZRANGE board 0 -1 WITHSCORES",
      '["Ada","10"]',
      "n log n",
      "Use integer indices and only WITHSCORES after stop.",
    ],
    [
      "ZCARD key",
      "Count scored members.",
      "Integer size",
      "ZADD board 10 Ada;ZCARD board",
      "1",
      "1",
    ],
  ],
  Vector: [
    [
      "VADD key member coordinate [coordinate ...]",
      "Insert a vector or replace an existing member. The first fixes the dimension.",
      "Integer 1 for insert or 0 for replacement",
      "VADD emb doctor 1 0",
      "1",
      "n + d",
      "Use finite coordinates and a nonzero vector matching the index dimension.",
    ],
    [
      "VGET key member",
      "Read the original coordinates.",
      "Bulk array or null bulk",
      "VADD emb doctor 1 0;VGET emb doctor",
      '["1","0"]',
      "d",
    ],
    [
      "VREM key member [member ...]",
      "Remove vectors by member name.",
      "Integer removed",
      "VADD emb doctor 1 0;VREM emb doctor",
      "1",
      "n + m",
    ],
    [
      "VSEARCH key k coordinate [coordinate ...]",
      "Rank every member by descending cosine similarity, breaking ties by member bytes.",
      "Alternating member and score array",
      "VADD emb doctor 1 0;VSEARCH emb 3 1 0",
      '["doctor","1"]',
      "n × (d + k)",
      "Use k from 1 to 100 and a finite nonzero query of matching dimension.",
    ],
  ],
  Transactions: [
    [
      "MULTI",
      "Begin queueing data commands on this connection.",
      "Simple OK",
      "MULTI",
      "OK",
      "1",
      "Nested calls fail.",
    ],
    [
      "EXEC",
      "Commit a queue or abort on a changed watch. Reads see earlier staged writes.",
      "Reply array or null array on conflict",
      "MULTI;SET x 1;GET x;EXEC",
      '["OK","1"]',
      "batch work",
      "Requires MULTI. A rejected queue or execution failure yields EXECABORT.",
    ],
    [
      "DISCARD",
      "Drop queued work and clear watches.",
      "Simple OK",
      "MULTI;SET x 1;DISCARD",
      "OK",
      "queue and watch cleanup",
      "Requires MULTI.",
    ],
    [
      "WATCH key [key ...]",
      "Track keys before MULTI. A change can invalidate EXEC.",
      "Simple OK",
      "WATCH score",
      "OK",
      "m",
      "Unavailable inside MULTI. Limit 1024 watched keys.",
    ],
    [
      "UNWATCH",
      "Release all watches before starting a transaction.",
      "Simple OK",
      "WATCH score;UNWATCH",
      "OK",
      "watches",
      "Unavailable inside MULTI.",
    ],
  ],
  "Pub/Sub": [
    [
      "PUBLISH channel payload",
      "Queue a message for exact and matching pattern subscriptions.",
      "Integer accepted deliveries",
      "PUBLISH news hello",
      "0",
      "patterns and deliveries",
      "Channels are limited to 1024 bytes.",
    ],
    ...["SUBSCRIBE", "UNSUBSCRIBE", "PSUBSCRIBE", "PUNSUBSCRIBE"].map(
      (n, i): Row => {
        const a = i > 1 ? "pattern" : "channel",
          v = i > 1 ? "news*" : "news";
        return [
          n + " " + (i % 2 ? "[" + a + " ...]" : a + " [" + a + " ...]"),
          (i % 2
            ? "Remove named subscriptions or omit names to remove all of this kind."
            : "Subscribe on this connection.") +
            (i > 1
              ? " Globs are case sensitive and wildcards stop at /."
              : " Exact channel matching."),
          "One acknowledgement array per name",
          (i % 2 ? n.replace("UN", "") + " " + v + ";" : "") + n + " " + v,
          JSON.stringify([n.toLowerCase(), v, String(1 - (i % 2))]),
          "subscriptions processed",
          "Use a dedicated streaming connection. Limit 1024 subscriptions and 1024 bytes per name.",
        ];
      },
    ),
  ],
  Persistence: [
    [
      "COMPACT",
      "Replace AOF history with a checkpoint of live entries. Pauses database operations.",
      "Simple OK",
      "COMPACT",
      "OK",
      "live bytes",
      "Requires writable AOF storage.",
    ],
  ],
  Replication: [
    [
      "REPLSTATUS",
      "Inspect role, synchronization state, byte offsets, lag and last successful poll time.",
      "Alternating field names and values",
      "REPLSTATUS",
      '["role","standalone","state","ready","applied_offset_bytes","-1","primary_offset_bytes","-1","lag_bytes","-1","last_success_unix_ms","-1"]',
      "1",
    ],
    [
      "REPLPREPARE FENCED",
      "Write a manual promotion checkpoint after independently fencing the old primary. Restart as primary to switch roles.",
      "Simple OK",
      "REPLPREPARE FENCED",
      "OK",
      "live bytes",
      "Requires a loaded replica, AOF, a fresh target and automatic failover disabled. FENCED is an assertion, never a fencing action.",
    ],
    ...["REPLSYNC", "REPLSYNCINFO"].map((n, i): Row => [
      n + (i ? " generation offset" : " [generation offset]"),
      "Stream a checkpoint or incremental records to another node. " +
        (i
          ? "Includes an integer head offset."
          : "Without arguments starts a legacy RELAY-SNAPSHOT stream."),
      "FULL or DELTA header, chunks and END for cursor requests",
      n + " - 0",
      "FULL with current cursor, then checkpoint stream",
      "transfer bytes",
      "Internal protocol. Use a 32-character generation and nonnegative offset or - 0 initially. Concurrent exports can return BUSY.",
    ]),
  ],
  Cluster: [
    [
      "CLUSTER SLOTS | KEYSLOT key",
      "Discover inclusive slot ranges and owners or calculate a key’s slot.",
      "Flat triples of bulk strings or an integer",
      "CLUSTER KEYSLOT {a{b",
      "0",
      "16384 slots or key bytes",
      "Requires static clustering. Multiple opening braces map to slot zero.",
    ],
  ],
};
const followUps: Record<
  string,
  [command: string, result: string, reason: string]
> = {
  PING: ["PING hello", "hello", "A supplied argument produces a bulk echo."],
  GET: ["GET missing", "(nil)", "A miss differs from an empty string."],
  MSET: [
    "MGET b a",
    '["blue","red"]',
    "Read committed strings in reverse order.",
  ],
  MGET: [
    "MGET a a",
    '["red","red"]',
    "Duplicate arguments preserve their positions.",
  ],
  APPEND: ["GET a", "gopher", "The length describes the joined value."],
  STRLEN: [
    "STRLEN missing",
    "0",
    "Length alone cannot distinguish an empty value from a miss.",
  ],
  INCR: ["DECR visits", "0", "Both operations update one decimal string."],
  DECR: ["INCR visits", "0", "Negative values are valid."],
  DEL: ["DEL a", "0", "Repeating a delete adds no removals."],
  EXISTS: ["EXISTS a missing", "1", "Only the live argument contributes."],
  TYPE: ["EXISTS absent", "0", "Inspecting a type never creates a key."],
  EXPIRE: ["EXPIRE a 0", "1", "Zero deletes immediately."],
  PEXPIRE: ["PERSIST a", "1", "Clear the deadline before six seconds elapse."],
  TTL: [
    "TTL missing",
    "-2",
    "Missing and persistent keys have distinct sentinels.",
  ],
  PTTL: ["PTTL missing", "-2", "The missing sentinel is independent of units."],
  PERSIST: ["TTL a", "-1", "The value survives without a deadline."],
  LPUSH: ["LRANGE q 0 -1", '["b","a"]', "Each argument became the new head."],
  RPUSH: ["LRANGE q 0 -1", '["a","b"]', "The tail preserves input order."],
  LPOP: ["LPOP q 2", '["b"]', "The result is capped by available elements."],
  RPOP: ["RPOP q 2", '["a"]', "The last pop removes the key."],
  LLEN: ["LLEN missing", "0", "An absent list counts as empty."],
  LRANGE: ["LRANGE q -1 -1", '["b"]', "Both bounds include the final item."],
  SADD: ["SADD tags go", "0", "The member already exists."],
  SREM: ["SMEMBERS tags", '["db"]', "Only the surviving member remains."],
  SMEMBERS: ["SISMEMBER tags Go", "0", "Case changes the bytes."],
  SISMEMBER: ["SISMEMBER tags Go", "0", "Names are case sensitive."],
  SCARD: ["SCARD missing", "0", "Missing and empty have the same cardinality."],
  HSET: ["HSET user name Lin", "0", "Replacing a field adds no new field."],
  HGET: ["HGET user email", "(nil)", "An absent field returns null."],
  HMGET: [
    "HMGET user name name",
    '["Ada","Ada"]',
    "Repeated names repeat results.",
  ],
  HGETALL: ["HLEN user", "1", "Two reply elements describe one field."],
  HDEL: ["TYPE user", "none", "Deleting the last field removes the hash."],
  HEXISTS: ["HEXISTS user email", "0", "A missing field returns zero."],
  HLEN: ["HLEN missing", "0", "An absent hash has no fields."],
  ZADD: ["ZADD board 12 Ada", "0", "Rescoring a member does not add it twice."],
  ZREM: ["TYPE board", "none", "The last removal also removed the sorted set."],
  ZSCORE: ["ZSCORE board Lin", "(nil)", "A miss differs from score zero."],
  ZRANK: [
    "ZRANK board Lin",
    "(nil)",
    "Null distinguishes absence from first place.",
  ],
  ZRANGE: [
    "ZRANGE board -1 -1",
    '["Ada"]',
    "Without WITHSCORES only names appear.",
  ],
  ZCARD: ["ZCARD missing", "0", "An absent board has no entries."],
  VADD: ["VADD emb doctor 0 1", "0", "An existing vector changes direction."],
  VGET: ["VGET emb unknown", "(nil)", "A missing member yields a null bulk."],
  VREM: ["TYPE emb", "none", "The next insert can choose another dimension."],
  VSEARCH: [
    "VSEARCH emb 1 -1 0",
    '["doctor","-1"]',
    "Opposite directions give a cosine of minus one.",
  ],
  MULTI: ["PING", "QUEUED", "Even PING waits for EXEC in a transaction."],
  EXEC: ["GET x", "1", "The write is visible outside the batch."],
  DISCARD: ["GET x", "(nil)", "Abandoned work never reached storage."],
  WATCH: ["UNWATCH", "OK", "Release watches before beginning a new batch."],
  UNWATCH: ["MULTI", "OK", "Queueing can begin without a watch."],
};
const reads =
  "PING GET EXISTS TYPE TTL PTTL MGET STRLEN LRANGE LLEN SISMEMBER SMEMBERS SCARD HGET HMGET HGETALL HEXISTS HLEN ZSCORE ZRANK ZRANGE ZCARD VGET VSEARCH REPLSTATUS CLUSTER".split(
    " ",
  );
export const commands = Object.entries(groups).flatMap(([category, rows]) =>
  rows.map(([syntax, summary, returns, example, expected, cost, error]) => {
    const name = syntax.split(" ")[0],
      collection = ["Hash", "List", "Sorted set", "Vector", "Set"].includes(
        category,
      );
    const data =
      collection || ["String", "Expiration", "Keys"].includes(category);
    const access = reads.includes(name) ? "Read" : data ? "Write" : "Control";
    const queued = data || name === "PING",
      local = queued || category === "Transactions";
    const roles =
      category === "Cluster"
        ? ["Cluster"]
        : name === "REPLPREPARE"
          ? ["Replica"]
          : name.startsWith("REPLSYNC")
            ? ["Primary"]
            : [
                "Standalone",
                "Primary",
                ...(["Transactions", "Pub/Sub"].includes(category)
                  ? []
                  : ["Cluster"]),
                ...(access === "Read" || ["AUTH", "QUIT"].includes(name)
                  ? ["Replica"]
                  : []),
              ];
    const file =
      category === "Vector"
        ? "engine/vectors"
        : collection
          ? "engine/collection_commands"
          : (
              {
                Transactions: "server/transaction",
                "Pub/Sub": "server/pubsub",
                Cluster: "server/sharding",
                Connection: name === "PING" ? "engine/engine" : "server/server",
                Replication:
                  name === "REPLSTATUS"
                    ? "server/replication_status"
                    : name === "REPLPREPARE"
                      ? "server/promotion"
                      : "server/replica",
                Expiration: "engine/expiration",
                Persistence: "engine/snapshot",
                String: ["SET", "GET"].includes(name)
                  ? "engine/engine"
                  : "engine/strings",
              } as Record<string, string>
            )[category] || "engine/engine";
    const ttl = collection
      ? "Updates retain the key deadline. Removing the last item deletes the key."
      : name === "SET"
        ? "Replaces any type and clears its TTL unless EX or PX supplies a new one."
        : name === "MSET"
          ? "All target deadlines clear."
          : ["APPEND", "INCR", "DECR"].includes(name)
            ? "Preserves the original deadline."
            : data
              ? "Expired keys count as absent."
              : "No independent key lifetime.";
    return {
      name,
      category,
      syntax,
      summary,
      returns,
      followUp: followUps[name],
      example: example.split(";"),
      expected,
      cost,
      error,
      access,
      roles,
      queued,
      local,
      file: "internal/" + file + ".go",
      ttl,
      collection,
      path: "commands/" + name.toLowerCase(),
    };
  }),
);
export type Command = (typeof commands)[number];
