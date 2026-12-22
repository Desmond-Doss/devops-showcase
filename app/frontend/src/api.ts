export interface Link {
  code: string;
  url: string;
  hits: number;
  createdAt: string;
}

async function request<T>(init?: RequestInit): Promise<T> {
  const res = await fetch("/api/links", init);
  const body = await res.json().catch(() => null);
  if (!res.ok) throw new Error(body?.error ?? `Request failed (${res.status})`);
  return body as T;
}

export const listLinks = () => request<Link[]>();

export const createLink = (url: string) =>
  request<Link>({
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ url }),
  });
