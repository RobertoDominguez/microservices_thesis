# Kubernetes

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

    checks_total.......: 2400    39.590572/s
    checks_succeeded...: 100.00% 2400 out of 2400
    checks_failed......: 0.00%   0 out of 2400

    ✓ status is 200
    ✓ response time < 700ms

    HTTP
    http_req_duration..............: avg=9.13ms min=3.19ms med=5.48ms max=161.52ms p(90)=10.8ms p(95)=13.04ms
      { expected_response:true }...: avg=9.13ms min=3.19ms med=5.48ms max=161.52ms p(90)=10.8ms p(95)=13.04ms
    http_req_failed................: 0.00%  0 out of 1200
    http_reqs......................: 1200   19.795286/s

    EXECUTION
    iteration_duration.............: avg=1s     min=1s     med=1s     max=1.16s    p(90)=1.01s  p(95)=1.01s  
    iterations.....................: 1200   19.795286/s
    vus............................: 20     min=20        max=20
    vus_max........................: 20     min=20        max=20

    NETWORK
    data_received..................: 407 kB 6.7 kB/s
    data_sent......................: 110 kB 1.8 kB/s




running (1m00.6s), 00/20 VUs, 1200 complete and 0 interrupted iterations
default ✓ [ 100% ] 20 VUs  1m0s



# Order Flow

  █ TOTAL RESULTS 

    checks_total.......: 1201    19.707734/s
    checks_succeeded...: 100.00% 1201 out of 1201
    checks_failed......: 0.00%   0 out of 1201

    ✓ login status is 200
    ✓ order created
    ✓ response time < 1000ms

    HTTP
    http_req_duration..............: avg=13.34ms min=8.08ms med=11.28ms max=107.6ms p(90)=16.96ms p(95)=20.24ms
      { expected_response:true }...: avg=13.34ms min=8.08ms med=11.28ms max=107.6ms p(90)=16.96ms p(95)=20.24ms
    http_req_failed................: 0.00%  0 out of 601
    http_reqs......................: 601    9.862072/s

    EXECUTION
    iteration_duration.............: avg=1.01s   min=1s     med=1.01s   max=1.1s    p(90)=1.01s   p(95)=1.02s  
    iterations.....................: 600    9.845663/s
    vus............................: 10     min=10       max=10
    vus_max........................: 10     min=10       max=10

    NETWORK
    data_received..................: 233 kB 3.8 kB/s
    data_sent......................: 251 kB 4.1 kB/s




running (1m00.9s), 00/10 VUs, 600 complete and 0 interrupted iterations
default ✓ [ 100% ] 10 VUs  1m0s


# Full Flow

  █ TOTAL RESULTS 

    checks_total.......: 1181    19.432363/s
    checks_succeeded...: 100.00% 1181 out of 1181
    checks_failed......: 0.00%   0 out of 1181

    ✓ login status is 200
    ✓ products status 200
    ✓ order status 201
    ✓ complete order 200
    ✓ notifications status 200

    HTTP
    http_req_duration..............: avg=6.86ms min=819.17µs med=8.2ms max=57.4ms p(90)=12.59ms p(95)=14.79ms
      { expected_response:true }...: avg=6.86ms min=819.17µs med=8.2ms max=57.4ms p(90)=12.59ms p(95)=14.79ms
    http_req_failed................: 0.00%  0 out of 1181
    http_reqs......................: 1181   19.432363/s

    EXECUTION
    iteration_duration.............: avg=1.02s  min=1.02s    med=1.02s max=1.06s  p(90)=1.03s   p(95)=1.04s  
    iterations.....................: 295    4.853977/s
    vus............................: 5      min=5         max=5
    vus_max........................: 5      min=5         max=5

    NETWORK
    data_received..................: 45 MB  741 kB/s
    data_sent......................: 451 kB 7.4 kB/s




running (1m00.8s), 0/5 VUs, 295 complete and 0 interrupted iterations
default ✓ [ 100% ] 5 VUs  1m0s




# Stress Test
  █ TOTAL RESULTS 

    checks_total.......: 55081  152.963846/s
    checks_succeeded...: 97.65% 53789 out of 55081
    checks_failed......: 2.34%  1292 out of 55081

    ✓ login status is 200
    ✓ products status 200
    ✓ search status 200
    ✓ order status 201
    ✓ complete order 200
    ✗ notifications status 200
      ↳  88% — ✓ 9724 / ✗ 1292

    HTTP
    http_req_duration..............: avg=571.3ms  min=855.66µs med=29.83ms max=9.59s p(90)=2.06s p(95)=4.43s
      { expected_response:true }...: avg=566.33ms min=855.66µs med=28.34ms max=9.59s p(90)=2.14s p(95)=4.49s
    http_req_failed................: 2.34% 1292 out of 55081
    http_reqs......................: 55081 152.963846/s

    EXECUTION
    iteration_duration.............: avg=2.85s    min=112.23ms med=2.19s   max=9.85s p(90)=6.11s p(95)=6.78s
    iterations.....................: 11016 30.592214/s
    vus............................: 1     min=1             max=200
    vus_max........................: 200   min=200           max=200

    NETWORK
    data_received..................: 72 GB 200 MB/s
    data_sent......................: 21 MB 58 kB/s




running (6m00.1s), 000/200 VUs, 11016 complete and 0 interrupted iterations
default ✓ [ 100% ] 000/200 VUs  6m0s