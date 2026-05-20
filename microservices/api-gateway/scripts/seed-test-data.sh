#!/usr/bin/env bash

set -e

BASE_URL="${BASE_URL:-http://localhost:8080}"

echo "== Seed test data =="
echo "Base URL: $BASE_URL"

echo "1) Register seller"
curl -s -X POST "$BASE_URL/api/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Seller",
    "email": "seller@test.com",
    "password": "123456",
    "role": "seller"
  }' > /tmp/seller_register.json || true

echo "2) Login seller"
SELLER_RESPONSE=$(curl -s -X POST "$BASE_URL/api/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "seller@test.com",
    "password": "123456"
  }')

SELLER_TOKEN=$(echo "$SELLER_RESPONSE" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

if [ -z "$SELLER_TOKEN" ]; then
  echo "Could not get seller token"
  echo "$SELLER_RESPONSE"
  exit 1
fi

echo "Seller token OK"

echo "3) Register customer"
curl -s -X POST "$BASE_URL/api/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Customer",
    "email": "customer@test.com",
    "password": "123456",
    "role": "customer"
  }' > /tmp/customer_register.json || true

echo "4) Login customer"
CUSTOMER_RESPONSE=$(curl -s -X POST "$BASE_URL/api/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "customer@test.com",
    "password": "123456"
  }')

CUSTOMER_TOKEN=$(echo "$CUSTOMER_RESPONSE" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

if [ -z "$CUSTOMER_TOKEN" ]; then
  echo "Could not get customer token"
  echo "$CUSTOMER_RESPONSE"
  exit 1
fi

echo "Customer token OK"

echo "5) Create products"

create_product() {
  NAME="$1"
  DESCRIPTION="$2"
  PRICE="$3"
  CATEGORY="$4"
  QUANTITY="$5"

  curl -s -X POST "$BASE_URL/api/products" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $SELLER_TOKEN" \
    -d "{
      \"name\": \"$NAME\",
      \"description\": \"$DESCRIPTION\",
      \"price\": $PRICE,
      \"category\": \"$CATEGORY\",
      \"quantity\": $QUANTITY
    }" > /dev/null || true
}

create_product "Burger Combo" "Burger with fries and a drink" 12.50 "Food" 1000000
create_product "Chicken Bucket" "Family fried chicken combo" 25.90 "Food" 80
create_product "Family Pizza" "Family-size pizza with cheese and pepperoni" 18.75 "Food" 60
create_product "Lenovo Laptop" "Laptop for work and study" 850.50 "Electronics" 40
create_product "Gaming Mouse" "RGB mouse for gaming" 25.00 "Electronics" 120
create_product "Mechanical Keyboard" "Backlit mechanical keyboard" 60.00 "Electronics" 70
create_product "Android Smartphone" "Mid-range smartphone" 320.00 "Electronics" 35
create_product "Bluetooth Headphones" "Wireless headphones" 45.00 "Electronics" 90
create_product "Premium Coffee" "Premium ground coffee 500g" 9.90 "Grocery" 200
create_product "Energy Drink Pack" "Pack of energy drinks" 15.00 "Grocery" 150

echo "6) Verify products"
curl -s "$BASE_URL/api/products" | head -c 500
echo ""
echo ""

echo "Seed completed"
echo "Seller: seller@test.com / 123456"
echo "Customer: customer@test.com / 123456"