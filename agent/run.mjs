const targetModel = process.env.ANTHROPIC_TARGET_MODEL || "deepseek-v4.1-flash-1017";
const sdkModel = process.env.ANTHROPIC_SDK_MODEL || "sonnet";
const maxTurns = Number.parseInt(process.env.AGENT_MAX_TURNS || "8", 10);
const timeoutSeconds = Number.parseInt(process.env.AGENT_TIMEOUT_SECONDS || "240", 10);

if (!process.env.ANTHROPIC_BASE_URL) {
  throw new Error("ANTHROPIC_BASE_URL is required");
}
if (!process.env.ANTHROPIC_API_KEY && !process.env.ANTHROPIC_AUTH_TOKEN) {
  throw new Error("ANTHROPIC_API_KEY is required");
}

// Claude Agent SDK validates the model alias during module startup. Configure
// the built-in Sonnet alias before loading the SDK, then route that alias to
// the TokenDance model ID.
process.env.ANTHROPIC_DEFAULT_SONNET_MODEL ||= targetModel;

const { query } = await import("@anthropic-ai/claude-agent-sdk");
const prompt = await readStdin();
const abortController = new AbortController();
const timeout = setTimeout(() => abortController.abort(), Math.max(timeoutSeconds, 10) * 1000);
let resultText = "";

try {
  const session = query({
    prompt,
    options: {
      abortController,
      model: sdkModel,
      maxTurns: Number.isFinite(maxTurns) && maxTurns > 0 ? maxTurns : 8,
      tools: ["WebSearch", "WebFetch"],
      allowedTools: ["WebSearch", "WebFetch"],
      permissionMode: "dontAsk",
      persistSession: false,
      // Do not inherit the developer machine's Claude settings. The Go
      // worker supplies the TokenDance endpoint and key explicitly.
      settingSources: [],
      stderr: (data) => process.stderr.write(data),
    },
  });

  for await (const message of session) {
    if (message.type === "assistant") {
      const content = message.message?.content;
      if (Array.isArray(content)) {
        for (const block of content) {
          if (block?.type === "text" && typeof block.text === "string") {
            resultText += block.text;
          }
        }
      }
    }
    if (message.type === "result") {
      if (message.subtype !== "success") {
        throw new Error(message.errors?.join("; ") || `agent result: ${message.subtype}`);
      }
      if (typeof message.result === "string" && message.result.trim() !== "") {
        resultText = message.result;
      }
    }
  }

  process.stdout.write(extractJson(resultText));
} finally {
  clearTimeout(timeout);
}

async function readStdin() {
  const chunks = [];
  for await (const chunk of process.stdin) {
    chunks.push(Buffer.from(chunk));
  }
  return Buffer.concat(chunks).toString("utf8").trim();
}

function extractJson(value) {
  const trimmed = value.trim();
  if (trimmed === "") {
    throw new Error("agent returned an empty response");
  }
  try {
    return JSON.stringify(JSON.parse(trimmed));
  } catch {
    const candidates = [
      [trimmed.indexOf("["), trimmed.lastIndexOf("]")],
      [trimmed.indexOf("{"), trimmed.lastIndexOf("}")],
    ].filter(([start, end]) => start >= 0 && end > start).sort((a, b) => a[0] - b[0]);
    for (const [start, end] of candidates) {
      try {
        return JSON.stringify(JSON.parse(trimmed.slice(start, end + 1)));
      } catch {
        // Try the next JSON-shaped section.
      }
    }
    throw new Error("agent response does not contain valid JSON");
  }
}
