import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  vus: 1,
  iterations: 5,
};

// Sample-code assumption: TARGET_URL comes from trusted, pre-validated
// configuration. Production code should validate the destination and enforce
// any allowlist policy before issuing requests.
const targetUrl = __ENV.TARGET_URL || "https://test.k6.io";

export default function () {
  const response = http.get(targetUrl);

  check(response, {
    "status is 200": (res) => res.status === 200,
  });

  sleep(1);
}
