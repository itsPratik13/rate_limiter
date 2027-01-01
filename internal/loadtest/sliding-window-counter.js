
import http from "k6/http";
import { check } from "k6";

export const options = {
    stages: [
        { duration: "30s", target: 10 },
        { duration: "1m", target: 20 },
        { duration: "30s", target: 30 },
        { duration: "1m", target: 30 },
        { duration: "30s", target: 0 },
    ],

    summaryTrendStats: [
        "avg", "min", "med", "max",
        "p(90)", "p(95)", "p(99)",
    ],

    thresholds: {
        http_req_duration: ["p(99)<500"],
    },
};

http.setResponseCallback(http.expectedStatuses(200, 429));

export default function () {
    const response = http.get("http://localhost:3000/slidingWindowCounter");

    check(response, {
        "allowed or rate limited": (r) =>
            r.status === 200 || r.status === 429,
        "no internal errors": (r) =>
            r.status !== 500 && r.status !== 503,
    });
}
