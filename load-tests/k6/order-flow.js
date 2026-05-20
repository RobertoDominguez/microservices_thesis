import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 10,
  duration: '1m',
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:30080';
const EMAIL = __ENV.CUSTOMER_EMAIL || 'customer@test.com';
const PASSWORD = __ENV.CUSTOMER_PASSWORD || '123456';
const PRODUCT_ID = Number(__ENV.PRODUCT_ID || 1);

export function setup() {
  const loginRes = http.post(
    `${BASE_URL}/api/auth/login`,
    JSON.stringify({
      email: EMAIL,
      password: PASSWORD,
    }),
    {
      headers: { 'Content-Type': 'application/json' },
    }
  );

  console.log(`Login status: ${loginRes.status}`);
  console.log(`Login body: ${loginRes.body}`);

  check(loginRes, {
    'login status is 200': (r) => r.status === 200,
  });

  if (loginRes.status !== 200) {
    throw new Error('Login failed, cannot continue order-flow test');
  }

  const body = JSON.parse(loginRes.body);

  return {
    token: body.token,
  };
}

export default function (data) {
  const payload = JSON.stringify({
    items: [
      {
        product_id: PRODUCT_ID,
        quantity: 1,
      },
    ],
  });

  const res = http.post(`${BASE_URL}/api/orders`, payload, {
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${data.token}`,
    },
  });

  check(res, {
    'order created': (r) => r.status === 201,
    'response time < 1000ms': (r) => r.timings.duration < 1000,
  });

  sleep(1);
}