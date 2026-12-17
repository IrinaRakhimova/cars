import { Fragment, useEffect, useRef, useState, type FormEvent } from "react";

type Turn = { role: "user" | "assistant"; text: string };

const MAX_TURNS = 20;
const MAX_CHARS = 2000;

// Show /models/<id> paths in replies as links; the app's click handler
// turns them into in-app navigation.
function Reply({ text }: { text: string }) {
  const parts = text.split(/(\/models\/\d+)/g);
  return (
    <>
      {parts.map((part, i) =>
        /^\/models\/\d+$/.test(part) ? (
          <a key={i} href={part}>
            {part}
          </a>
        ) : (
          <Fragment key={i}>{part}</Fragment>
        ),
      )}
    </>
  );
}

export function Chat() {
  const [open, setOpen] = useState(false);
  const [turns, setTurns] = useState<Turn[]>([]);
  const [draft, setDraft] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const log = useRef<HTMLDivElement>(null);

  useEffect(() => {
    log.current?.scrollTo(0, log.current.scrollHeight);
  }, [turns, busy, open]);

  async function send(event: FormEvent) {
    event.preventDefault();
    const text = draft.trim();
    if (!text || busy) return;
    const next: Turn[] = [...turns, { role: "user", text }];
    // Send the most recent turns, starting with a user message.
    let recent = next.slice(-MAX_TURNS);
    if (recent[0].role !== "user") recent = recent.slice(1);
    setTurns(next);
    setDraft("");
    setError("");
    setBusy(true);
    try {
      const response = await fetch("/api/chat", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ messages: recent }),
      });
      const body: { reply?: string; error?: string } = await response.json();
      if (!response.ok || !body.reply)
        throw new Error(body.error || "Something went wrong.");
      setTurns([...next, { role: "assistant", text: body.reply }]);
    } catch (err) {
      // Drop the unanswered question so roles keep alternating.
      setTurns(turns);
      setDraft(text);
      setError(err instanceof Error ? err.message : "Something went wrong.");
    } finally {
      setBusy(false);
    }
  }

  if (!open)
    return (
      <button className="chat-launcher" onClick={() => setOpen(true)}>
        Ask our concierge
      </button>
    );

  return (
    <section className="chat-panel" aria-label="Fleet concierge chat">
      <div className="chat-header">
        <span>Fleet Concierge</span>
        <button
          className="chat-close"
          onClick={() => setOpen(false)}
          aria-label="Close chat"
        >
          ×
        </button>
      </div>
      <div className="chat-log" ref={log} aria-live="polite">
        {turns.length === 0 && (
          <p className="chat-hint">
            Ask about our cars: specifications, comparisons, recommendations or
            rental price estimates.
          </p>
        )}
        {turns.map((turn, i) => (
          <div key={i} className={"chat-message chat-" + turn.role}>
            {turn.role === "assistant" ? <Reply text={turn.text} /> : turn.text}
          </div>
        ))}
        {busy && <div className="chat-message chat-assistant">…</div>}
        {error && <p className="chat-error">{error}</p>}
      </div>
      <form className="chat-form" onSubmit={send}>
        <input
          value={draft}
          onChange={(event) => setDraft(event.target.value)}
          maxLength={MAX_CHARS}
          placeholder="e.g. Which SUVs do you have?"
          aria-label="Your question"
          disabled={busy}
          autoFocus
        />
        <button type="submit" disabled={busy || !draft.trim()}>
          Send
        </button>
      </form>
    </section>
  );
}
