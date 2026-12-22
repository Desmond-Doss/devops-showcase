import { type FormEvent, useCallback, useEffect, useState } from "react";
import { createLink, type Link, listLinks } from "./api";

const shortUrl = (code: string) => `${window.location.origin}/r/${code}`;
const message = (e: unknown) => (e instanceof Error ? e.message : "Something went wrong");

export function App() {
  const [links, setLinks] = useState<Link[] | null>(null);
  const [url, setUrl] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [copied, setCopied] = useState("");

  const refresh = useCallback(
    () => listLinks().then(setLinks, (e) => setError(message(e))),
    [],
  );

  useEffect(() => {
    void refresh();
    window.addEventListener("focus", refresh); // hit counts change in other tabs
    return () => window.removeEventListener("focus", refresh);
  }, [refresh]);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      await createLink(url);
      setUrl("");
      await refresh();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }

  async function copy(code: string) {
    try {
      await navigator.clipboard.writeText(shortUrl(code));
      setCopied(code);
    } catch {
      setError("Could not copy. Open the link and copy its address instead.");
    }
  }

  return (
    <main>
      <h1>Shortlink</h1>
      <form onSubmit={submit}>
        <label htmlFor="url">Long address</label>
        <div className="row">
          <input
            id="url"
            type="url"
            required
            placeholder="https://example.com/a/very/long/path"
            value={url}
            onChange={(e) => setUrl(e.target.value)}
          />
          <button type="submit" disabled={busy}>
            {busy ? "Shortening…" : "Shorten"}
          </button>
        </div>
        <p className="error" role="alert">{error}</p>
      </form>

      <h2>Recent links</h2>
      {links?.length === 0 && <p className="muted">No links yet. Shorten the first one above.</p>}
      <ul>
        {links?.map((link) => (
          <li key={link.code}>
            <div className="target">
              <a href={shortUrl(link.code)} target="_blank" rel="noreferrer">/r/{link.code}</a>
              <span className="muted" title={link.url}>{link.url}</span>
            </div>
            <span className="hits">{link.hits} {link.hits === 1 ? "visit" : "visits"}</span>
            <button type="button" className="quiet" onClick={() => copy(link.code)}>
              {copied === link.code ? "Copied" : "Copy"}
            </button>
          </li>
        ))}
      </ul>
    </main>
  );
}
