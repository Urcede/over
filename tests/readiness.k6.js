import http from "k6/http";
import { sleep } from "k6";

http.setResponseCallback(http.expectedStatuses(200));

export const options = {
  vus: 2,
  duration: "30s",
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<500"],
  },
};

export default function () {
  http.get("http://caddy/ready", { timeout: "3s" });
  sleep(1);
}
