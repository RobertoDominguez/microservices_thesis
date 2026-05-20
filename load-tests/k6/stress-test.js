import http from 'k6/http';
import { check } from 'k6';

export const options = {
  stages: [
    { duration: '1m', target: 20 },
    { duration: '1m', target: 50 },
    { duration: '1m', target: 100 },
    { duration: '1m', target: 150 },
    { duration: '1m', target: 200 },
    { duration: '1m', target: 0 },
  ],
  thresholds: {
    http_req_failed: ['rate<0.05'],
    http_req_duration: ['p(95)<1000'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const CUSTOMER_EMAIL = __ENV.CUSTOMER_EMAIL || 'customer@test.com';
const CUSTOMER_PASSWORD = __ENV.CUSTOMER_PASSWORD || '123456';
const PRODUCT_ID = Number(__ENV.PRODUCT_ID || 1);

export function setup() {
  const loginRes = http.post(
    `${BASE_URL}/api/auth/login`,
    JSON.stringify({
      email: CUSTOMER_EMAIL,
      password: CUSTOMER_PASSWORD,
    }),
    {
      headers: {
        'Content-Type': 'application/json',
      },
    }
  );

  check(loginRes, {
    'login status is 200': (r) => r.status === 200,
  });

  if (loginRes.status !== 200) {
    console.log(`Login failed: ${loginRes.status}`);
    console.log(loginRes.body);
    throw new Error('Login failed');
  }

  const body = JSON.parse(loginRes.body);

  return {
    token: body.token,
  };
}

export default function (data) {
  const headers = {
    'Content-Type': 'application/json',
    Authorization: `Bearer ${data.token}`,
  };

  const productsRes = http.get(`${BASE_URL}/api/products`, { headers });

  check(productsRes, {
    'products status 200': (r) => r.status === 200,
  });

  const searchRes = http.get(`${BASE_URL}/api/products?q=burger`, { headers });

  check(searchRes, {
    'search status 200': (r) => r.status === 200,
  });

  const orderRes = http.post(
    `${BASE_URL}/api/orders`,
    JSON.stringify({
      items: [
        {
          product_id: PRODUCT_ID,
          quantity: 1,
        },
      ],
    }),
    { headers }
  );

  check(orderRes, {
    'order status 201': (r) => r.status === 201,
  });

  if (orderRes.status === 201) {
    const order = JSON.parse(orderRes.body);

    const completeRes = http.put(
      `${BASE_URL}/api/orders/${order.id}/complete`,
      null,
      { headers }
    );

    check(completeRes, {
      'complete order 200': (r) => r.status === 200,
    });
  }

  const notificationsRes = http.get(`${BASE_URL}/api/notifications`, { headers });

  check(notificationsRes, {
    'notifications status 200': (r) => r.status === 200,
  });
}