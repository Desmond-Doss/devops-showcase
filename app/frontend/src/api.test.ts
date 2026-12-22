import { afterEach, expect, test, vi } from "vitest";
import { createLink } from "./api";

afterEach(() => vi.unstubAllGlobals());

const respond = (body: string, status: number) =>
  vi.stubGlobal("fetch", vi.fn(async () => new Response(body, { status })));

test("returns the created link", async () => {
  respond('{"code":"abc"}', 201);
  await expect(createLink("https://example.com")).resolves.toMatchObject({ code: "abc" });
});

test("surfaces the server's message", async () => {
  respond('{"error":"bad url"}', 422);
  await expect(createLink("x")).rejects.toThrow("bad url");
});

test("survives a non-JSON error", async () => {
  respond("<html>", 502);
  await expect(createLink("x")).rejects.toThrow("Request failed (502)");
});
