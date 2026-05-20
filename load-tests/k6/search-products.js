import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 20,
  duration: '1m',
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:30080';

export default function () {
  const res = http.get(`${BASE_URL}/api/products?q=burger`);

  check(res, {
    'status is 200': (r) => r.status === 200,
    'response time < 700ms': (r) => r.timings.duration < 700,
  });

  sleep(1);
}