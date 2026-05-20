Framework HTTP: Gin
ORM: GORM
DB: PostgreSQL
Auth: JWT + bcrypt
Config: godotenv
UUID: google/uuid


# generate go.sum
docker run --rm -v "${PWD}:/app" -w /app golang:1.25 go mod tidy

# test
docker compose up --build
# or
make dev-build

# prod
docker build -t ecommerce-monolith:latest .
kubectl apply -f k8s/monolith-deployment.yaml


# modules
Auth
- Register
- Login
- Me
- Logout
- JWT
- Roles: customer / seller

Products
- List products
- View product
- Create product as seller
- Update only my own products
- Delete only my own products
- seller_id associated with the product

Inventory
- List inventory
- View inventory by product
- List seller's own inventory
- Update stock only if the product belongs to the seller
- Reserve stock
- Release stock
- Commit stock to fulfill orders

Orders
- Create order as customer
- Reserve stock when creating order
- Fulfill order
- Cancel order
- List customer orders
- View order details

Notifications
- Create internal notifications when creating/fulfilling/canceling orders
- List notifications
- View notification
- Mark as read
- Mark all as read