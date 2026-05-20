# Kubernetes 2 replicas

# Products Read

  █ TOTAL RESULTS 

    checks_total.......: 2400    39.855482/s
    checks_succeeded...: 100.00% 2400 out of 2400
    checks_failed......: 0.00%   0 out of 2400

    ✓ status is 200
    ✓ response time < 500ms

    HTTP
    http_req_duration..............: avg=2.21ms min=566.76µs med=1.7ms max=76.17ms p(90)=2.71ms p(95)=3.05ms
      { expected_response:true }...: avg=2.21ms min=566.76µs med=1.7ms max=76.17ms p(90)=2.71ms p(95)=3.05ms
    http_req_failed................: 0.00%  0 out of 1200
    http_reqs......................: 1200   19.927741/s

    EXECUTION
    iteration_duration.............: avg=1s     min=1s       med=1s    max=1.08s   p(90)=1s     p(95)=1s    
    iterations.....................: 1200   19.927741/s
    vus............................: 20     min=20        max=20
    vus_max........................: 20     min=20        max=20

    NETWORK
    data_received..................: 2.7 MB 45 kB/s
    data_sent......................: 100 kB 1.7 kB/s




running (1m00.2s), 00/20 VUs, 1200 complete and 0 interrupted iterations
default ✓ [ 100% ] 20 VUs  1m0s


# Search products

  █ TOTAL RESULTS 

    checks_total.......: 2400    39.734711/s
    checks_succeeded...: 100.00% 2400 out of 2400
    checks_failed......: 0.00%   0 out of 2400

    ✓ status is 200
    ✓ response time < 700ms

    HTTP
    http_req_duration..............: avg=5.63ms min=2.85ms med=4.59ms max=45.61ms p(90)=7.21ms p(95)=10.68ms
      { expected_response:true }...: avg=5.63ms min=2.85ms med=4.59ms max=45.61ms p(90)=7.21ms p(95)=10.68ms
    http_req_failed................: 0.00%  0 out of 1200
    http_reqs......................: 1200   19.867356/s

    EXECUTION
    iteration_duration.............: avg=1s     min=1s     med=1s     max=1.04s   p(90)=1s     p(95)=1.01s  
    iterations.....................: 1200   19.867356/s
    vus............................: 20     min=20        max=20
    vus_max........................: 20     min=20        max=20

    NETWORK
    data_received..................: 407 kB 6.7 kB/s
    data_sent......................: 110 kB 1.8 kB/s




running (1m00.4s), 00/20 VUs, 1200 complete and 0 interrupted iterations
default ✓ [ 100% ] 20 VUs  1m0s



# Order Flow

  █ TOTAL RESULTS 

    checks_total.......: 1201    19.732506/s
    checks_succeeded...: 100.00% 1201 out of 1201
    checks_failed......: 0.00%   0 out of 1201

    ✓ login status is 200
    ✓ order created
    ✓ response time < 1000ms

    HTTP
    http_req_duration..............: avg=12.21ms min=8.3ms med=11.12ms max=63.63ms p(90)=15.19ms p(95)=16.91ms
      { expected_response:true }...: avg=12.21ms min=8.3ms med=11.12ms max=63.63ms p(90)=15.19ms p(95)=16.91ms
    http_req_failed................: 0.00%  0 out of 601
    http_reqs......................: 601    9.874468/s

    EXECUTION
    iteration_duration.............: avg=1.01s   min=1s    med=1.01s   max=1.06s   p(90)=1.01s   p(95)=1.01s  
    iterations.....................: 600    9.858038/s
    vus............................: 10     min=10       max=10
    vus_max........................: 10     min=10       max=10

    NETWORK
    data_received..................: 235 kB 3.9 kB/s
    data_sent......................: 251 kB 4.1 kB/s




running (1m00.9s), 00/10 VUs, 600 complete and 0 interrupted iterations
default ✓ [ 100% ] 10 VUs  1m0s

# Full Flow

  █ TOTAL RESULTS 

    checks_total.......: 1181    19.396352/s
    checks_succeeded...: 100.00% 1181 out of 1181
    checks_failed......: 0.00%   0 out of 1181

    ✓ login status is 200
    ✓ products status 200
    ✓ order status 201
    ✓ complete order 200
    ✓ notifications status 200

    HTTP
    http_req_duration..............: avg=7.35ms min=893.98µs med=8.59ms max=58.39ms p(90)=11.31ms p(95)=12.76ms
      { expected_response:true }...: avg=7.35ms min=893.98µs med=8.59ms max=58.39ms p(90)=11.31ms p(95)=12.76ms
    http_req_failed................: 0.00%  0 out of 1181
    http_reqs......................: 1181   19.396352/s

    EXECUTION
    iteration_duration.............: avg=1.03s  min=1.02s    med=1.02s  max=1.06s   p(90)=1.03s   p(95)=1.03s  
    iterations.....................: 295    4.844982/s
    vus............................: 5      min=5         max=5
    vus_max........................: 5      min=5         max=5

    NETWORK
    data_received..................: 104 MB 1.7 MB/s
    data_sent......................: 451 kB 7.4 kB/s




running (1m00.9s), 0/5 VUs, 295 complete and 0 interrupted iterations
default ✓ [ 100% ] 5 VUs  1m0s




# Stress Test
  █ TOTAL RESULTS 

    checks_total.......: 99487  276.255994/s
    checks_succeeded...: 99.40% 98894 out of 99487
    checks_failed......: 0.59%  593 out of 99487

    ✓ login status is 200
    ✓ products status 200
    ✓ search status 200
    ✗ order status 201
      ↳  97% — ✓ 19554 / ✗ 429
    ✗ complete order 200
      ↳  99% — ✓ 19390 / ✗ 164
    ✓ notifications status 200

    HTTP
    http_req_duration..............: avg=314.79ms min=763.52µs med=33.59ms  max=5.24s  p(90)=1.03s p(95)=1.67s
      { expected_response:true }...: avg=310.88ms min=763.52µs med=33.77ms  max=5.24s  p(90)=1.03s p(95)=1.65s
    http_req_failed................: 0.59% 593 out of 99487
    http_reqs......................: 99487 276.255994/s

    EXECUTION
    iteration_duration.............: avg=1.56s    min=28.15ms  med=941.08ms max=11.38s p(90)=3.91s p(95)=5.05s
    iterations.....................: 19983 55.488893/s
    vus............................: 1     min=1            max=200
    vus_max........................: 200   min=200          max=200

    NETWORK
    data_received..................: 53 GB 148 MB/s
    data_sent......................: 38 MB 105 kB/s




running (6m00.1s), 000/200 VUs, 19983 complete and 0 interrupted iterations
default ✓ [ 100% ] 000/200 VUs  6m0s
time="2026-05-20T21:15:12Z" level=error msg="thresholds on metrics 'http_req_duration' have been crossed"