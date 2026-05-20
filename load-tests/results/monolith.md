# Monolith

# Products Read

  █ TOTAL RESULTS 

    checks_total.......: 2400    39.85733/s
    checks_succeeded...: 100.00% 2400 out of 2400
    checks_failed......: 0.00%   0 out of 2400

    ✓ status is 200
    ✓ response time < 500ms

    HTTP
    http_req_duration..............: avg=2.49ms min=821.66µs med=1.33ms max=48.88ms p(90)=2.35ms p(95)=8.27ms
      { expected_response:true }...: avg=2.49ms min=821.66µs med=1.33ms max=48.88ms p(90)=2.35ms p(95)=8.27ms
    http_req_failed................: 0.00%  0 out of 1200
    http_reqs......................: 1200   19.928665/s

    EXECUTION
    iteration_duration.............: avg=1s     min=1s       med=1s     max=1.05s   p(90)=1s     p(95)=1s    
    iterations.....................: 1200   19.928665/s
    vus............................: 20     min=20        max=20
    vus_max........................: 20     min=20        max=20

    NETWORK
    data_received..................: 4.7 MB 79 kB/s
    data_sent......................: 98 kB  1.6 kB/s




running (1m00.2s), 00/20 VUs, 1200 complete and 0 interrupted iterations
default ✓ [ 100% ] 20 VUs  1m0s

# Search products

  █ TOTAL RESULTS 

    checks_total.......: 2400    39.873609/s
    checks_succeeded...: 100.00% 2400 out of 2400
    checks_failed......: 0.00%   0 out of 2400

    ✓ status is 200
    ✓ response time < 700ms

    HTTP
    http_req_duration..............: avg=2.12ms min=758.8µs med=1.31ms max=33.78ms p(90)=2.2ms p(95)=7.9ms
      { expected_response:true }...: avg=2.12ms min=758.8µs med=1.31ms max=33.78ms p(90)=2.2ms p(95)=7.9ms
    http_req_failed................: 0.00%  0 out of 1200
    http_reqs......................: 1200   19.936804/s

    EXECUTION
    iteration_duration.............: avg=1s     min=1s      med=1s     max=1.03s   p(90)=1s    p(95)=1s   
    iterations.....................: 1200   19.936804/s
    vus............................: 20     min=20        max=20
    vus_max........................: 20     min=20        max=20

    NETWORK
    data_received..................: 600 kB 10 kB/s
    data_sent......................: 109 kB 1.8 kB/s




running (1m00.2s), 00/20 VUs, 1200 complete and 0 interrupted iterations
default ✓ [ 100% ] 20 VUs  1m0s



# Order Flow

  █ TOTAL RESULTS 

    checks_total.......: 1201    19.696087/s
    checks_succeeded...: 100.00% 1201 out of 1201
    checks_failed......: 0.00%   0 out of 1201

    ✓ login status is 200
    ✓ order created
    ✓ response time < 1000ms

    HTTP
    http_req_duration..............: avg=13.64ms min=8.2ms med=11.39ms max=59.03ms p(90)=19.3ms p(95)=22.23ms
      { expected_response:true }...: avg=13.64ms min=8.2ms med=11.39ms max=59.03ms p(90)=19.3ms p(95)=22.23ms
    http_req_failed................: 0.00%  0 out of 601
    http_reqs......................: 601    9.856243/s

    EXECUTION
    iteration_duration.............: avg=1.01s   min=1s    med=1.01s   max=1.05s   p(90)=1.02s  p(95)=1.02s  
    iterations.....................: 600    9.839844/s
    vus............................: 10     min=10       max=10
    vus_max........................: 10     min=10       max=10

    NETWORK
    data_received..................: 539 kB 8.8 kB/s
    data_sent......................: 250 kB 4.1 kB/s




running (1m01.0s), 00/10 VUs, 600 complete and 0 interrupted iterations
default ✓ [ 100% ] 10 VUs  1m0s


# Full Flow

  █ TOTAL RESULTS 

    checks_total.......: 1181    19.366698/s
    checks_succeeded...: 100.00% 1181 out of 1181
    checks_failed......: 0.00%   0 out of 1181

    ✓ login status is 200
    ✓ products status 200
    ✓ order status 201
    ✓ complete order 200
    ✓ notifications status 200

    HTTP
    http_req_duration..............: avg=7.47ms min=904.1µs med=7.95ms max=56.85ms p(90)=13.97ms p(95)=18.44ms
      { expected_response:true }...: avg=7.47ms min=904.1µs med=7.95ms max=56.85ms p(90)=13.97ms p(95)=18.44ms
    http_req_failed................: 0.00%  0 out of 1181
    http_reqs......................: 1181   19.366698/s

    EXECUTION
    iteration_duration.............: avg=1.03s  min=1.02s   med=1.02s  max=1.09s   p(90)=1.04s   p(95)=1.05s  
    iterations.....................: 295    4.837575/s
    vus............................: 5      min=5         max=5
    vus_max........................: 5      min=5         max=5

    NETWORK
    data_received..................: 77 MB  1.3 MB/s
    data_sent......................: 450 kB 7.4 kB/s




running (1m01.0s), 0/5 VUs, 295 complete and 0 interrupted iterations
default ✓ [ 100% ] 5 VUs  1m0s




# Stress Test

  █ TOTAL RESULTS 

    checks_total.......: 116312 323.024161/s
    checks_succeeded...: 48.64% 56576 out of 116312
    checks_failed......: 51.35% 59736 out of 116312

    ✓ login status is 200
    ✗ products status 200
      ↳  46% — ✓ 12463 / ✗ 14133
    ✗ search status 200
      ↳  46% — ✓ 12425 / ✗ 14171
    ✗ order status 201
      ↳  37% — ✓ 9927 / ✗ 16669
    ✗ complete order 200
      ↳  89% — ✓ 8864 / ✗ 1063
    ✗ notifications status 200
      ↳  48% — ✓ 12896 / ✗ 13700

    HTTP
    http_req_duration..............: avg=269.85ms min=789.72µs med=82.77ms  max=29.95s p(90)=429.75ms p(95)=925.58ms
      { expected_response:true }...: avg=187.21ms min=789.72µs med=47.98ms  max=13.55s p(90)=473.22ms p(95)=710.21ms
    http_req_failed................: 51.35% 59736 out of 116312
    http_reqs......................: 116312 323.024161/s

    EXECUTION
    iteration_duration.............: avg=1.18s    min=19.5ms   med=578.01ms max=30.18s p(90)=2.98s    p(95)=4.46s   
    iterations.....................: 26596  73.862977/s
    vus............................: 1      min=1               max=199
    vus_max........................: 200    min=200             max=200

    NETWORK
    data_received..................: 42 GB  118 MB/s
    data_sent......................: 44 MB  122 kB/s




running (6m00.1s), 000/200 VUs, 26596 complete and 0 interrupted iterations
default ✓ [ 100% ] 000/200 VUs  6m0s
time="2026-05-20T21:35:21Z" level=error msg="thresholds on metrics 'http_req_failed' have been crossed"