#!/usr/bin/env bash

set -e

BASE_URL="${BASE_URL:-http://localhost:8080}"

echo "== Functional test flow =="
echo "Base URL: $BASE_URL"

SELLER_EMAIL="seller.flow@test.com"
CUSTOMER_EMAIL="customer.flow@test.com"
PASSWORD="123456"

echo "1) Register seller"
curl -s -X POST "$BASE_URL/api/auth/register" \
  -H "Content-Type: application/json" \
  -d "{
    \"name\": \"Seller Flow\",
    \"email\": \"$SELLER_EMAIL\",
    \"password\": \"$PASSWORD\",
    \"role\": \"seller\"
  }" > /dev/null || true

echo "2) Login seller"
SELLER_RESPONSE=$(curl -s -X POST "$BASE_URL/api/auth/login" \
  -H "Content-Type: application/json" \
  -d "{
    \"email\": \"$SELLER_EMAIL\",
    \"password\": \"$PASSWORD\"
  }")

SELLER_TOKEN=$(echo "$SELLER_RESPONSE" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

if [ -z "$SELLER_TOKEN" ]; then
  echo "Seller login failed"
  echo "$SELLER_RESPONSE"
  exit 1
fi

echo "3) Create product"
PRODUCT_RESPONSE=$(curl -s -X POST "$BASE_URL/api/products" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $SELLER_TOKEN" \
  -d '{
    "name": "Test Flow Product",
    "description": "Product created by functional test",
    "price": 10.50,
    "category": "Test",
    "quantity": 20
  }')

PRODUCT_ID=$(echo "$PRODUCT_RESPONSE" | sed -n 's/.*"id":\([0-9]*\).*/\1/p')

if [ -z "$PRODUCT_ID" ]; then
  echo "Product creation failed"
  echo "$PRODUCT_RESPONSE"
  exit 1
fi

echo "Product created with ID: $PRODUCT_ID"

echo "4) Verify inventory"
INVENTORY_RESPONSE=$(curl -s "$BASE_URL/api/inventory/$PRODUCT_ID")

echo "$INVENTORY_RESPONSE" | grep -q '"quantity":20' || {
  echo "Inventory was not created correctly"
  echo "$INVENTORY_RESPONSE"
  exit 1
}

echo "Inventory OK"

echo "5) Register customer"
curl -s -X POST "$BASE_URL/api/auth/register" \
  -H "Content-Type: application/json" \
  -d "{
    \"name\": \"Customer Flow\",
    \"email\": \"$CUSTOMER_EMAIL\",
    \"password\": \"$PASSWORD\",
    \"role\": \"customer\"
  }" > /dev/null || true

echo "6) Login customer"
CUSTOMER_RESPONSE=$(curl -s -X POST "$BASE_URL/api/auth/login" \
  -H "Content-Type: application/json" \
  -d "{
    \"email\": \"$CUSTOMER_EMAIL\",
    \"password\": \"$PASSWORD\"
  }")

CUSTOMER_TOKEN=$(echo "$CUSTOMER_RESPONSE" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

if [ -z "$CUSTOMER_TOKEN" ]; then
  echo "Customer login failed"
  echo "$CUSTOMER_RESPONSE"
  exit 1
fi

echo "7) Create order"
ORDER_RESPONSE=$(curl -s -X POST "$BASE_URL/api/orders" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" \
  -d "{
    \"items\": [
      {
        \"product_id\": $PRODUCT_ID,
        \"quantity\": 2
      }
    ]
  }")

ORDER_ID=$(echo "$ORDER_RESPONSE" | sed -n 's/.*"id":\([0-9]*\).*/\1/p')

if [ -z "$ORDER_ID" ]; then
  echo "Order creation failed"
  echo "$ORDER_RESPONSE"
  exit 1
fi

echo "Order created with ID: $ORDER_ID"

echo "8) Verify inventory reserved"
INVENTORY_RESERVED=$(curl -s "$BASE_URL/api/inventory/$PRODUCT_ID")

echo "$INVENTORY_RESERVED" | grep -q '"reserved":2' || {
  echo "Inventory was not reserved correctly"
  echo "$INVENTORY_RESERVED"
  exit 1
}

echo "Inventory reserved OK"

echo "9) Complete order"
COMPLETE_RESPONSE=$(curl -s -X PUT "$BASE_URL/api/orders/$ORDER_ID/complete" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN")

echo "$COMPLETE_RESPONSE" | grep -q '"status":"completed"' || {
  echo "Order was not completed"
  echo "$COMPLETE_RESPONSE"
  exit 1
}

echo "Order completed OK"

echo "10) Verify inventory committed"
INVENTORY_COMMITTED=$(curl -s "$BASE_URL/api/inventory/$PRODUCT_ID")

echo "$INVENTORY_COMMITTED" | grep -q '"quantity":18' || {
  echo "Inventory was not committed correctly"
  echo "$INVENTORY_COMMITTED"
  exit 1
}

echo "Inventory committed OK"

echo "11) Wait notification event"
sleep 2

NOTIFICATIONS_RESPONSE=$(curl -s "$BASE_URL/api/notifications" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN")

echo "$NOTIFICATIONS_RESPONSE" | grep -q 'OrderCompleted' || {
  echo "Notification was not generated"
  echo "$NOTIFICATIONS_RESPONSE"
  exit 1
}

echo "Notification OK"

echo "== Functional test passed =="