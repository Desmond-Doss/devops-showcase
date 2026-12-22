// Creates a few links, then follows them under load. The thresholds match the
// alerts in deploy/shortlink/templates/monitoring.yaml.
import http from "k6/http";
import { check } from "k6";

const base = __ENV.BASE_URL || "http://shortlink.localhost:8080";

export const options = {
  stages: [
    { duration: "10s", target: 20 },
    { duration: "30s", target: 20 },
    { duration: "5s", target: 0 },
  ],
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<500"],
    checks: ["rate>0.99"],
  },
};

export function setup() {
  return Array.from({ length: 5 }, (_, i) => {
    const res = http.post(`${base}/api/links`, JSON.stringify({ url: `https://example.com/load/${i}` }));
    if (res.status !== 201) throw new Error(`setup failed: ${res.status} ${res.body}`);
    return res.json("code");
  });
}

export default function (codes) {
  const code = codes[Math.floor(Math.random() * codes.length)];
  const res = http.get(`${base}/r/${code}`, { redirects: 0, tags: { name: "/r/:code" } });
  check(res, { "redirects": (r) => r.status === 302 });
}
