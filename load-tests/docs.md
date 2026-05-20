# with docker
docker run --rm --network host -e BASE_URL=http://localhost:8080 -v "$PWD/load-tests/k6:/scripts" grafana/k6 run /scripts/products-read.js


# LOAD TESTS

# seed services
BASE_URL=http://localhost:8080 load-tests/scripts/seed-test-data.sh

# docker services & monolith

docker run --rm --network host -e BASE_URL=http://localhost:8080 -v "$PWD/load-tests/k6:/scripts" grafana/k6 run /scripts/products-read.js
docker run --rm --network host -e BASE_URL=http://localhost:8080 -v "$PWD/load-tests/k6:/scripts" grafana/k6 run /scripts/search-products.js
docker run --rm --network host -e BASE_URL=http://localhost:8080 -v "$PWD/load-tests/k6:/scripts" grafana/k6 run /scripts/order-flow.js
docker run --rm --network host -e BASE_URL=http://localhost:8080 -v "$PWD/load-tests/k6:/scripts" grafana/k6 run /scripts/full-flow.js
docker run --rm --network host -e BASE_URL=http://localhost:8080 -v "$PWD/load-tests/k6:/scripts" grafana/k6 run /scripts/stress-test.js

# microservices
BASE_URL=http://localhost:30080 load-tests/scripts/seed-test-data.sh

docker run --rm --network host -e BASE_URL=http://localhost:30080 -v "$PWD/load-tests/k6:/scripts" grafana/k6 run /scripts/products-read.js
docker run --rm --network host -e BASE_URL=http://localhost:30080 -v "$PWD/load-tests/k6:/scripts" grafana/k6 run /scripts/search-products.js
docker run --rm --network host -e BASE_URL=http://localhost:30080 -v "$PWD/load-tests/k6:/scripts" grafana/k6 run /scripts/order-flow.js
docker run --rm --network host -e BASE_URL=http://localhost:30080 -v "$PWD/load-tests/k6:/scripts" grafana/k6 run /scripts/full-flow.js
docker run --rm --network host -e BASE_URL=http://localhost:30080 -v "$PWD/load-tests/k6:/scripts" grafana/k6 run /scripts/stress-test.js