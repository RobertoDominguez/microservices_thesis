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


# Services (Docker)

# Products Read

  █ TOTAL RESULTS 

    checks_total.......: 2400    39.869559/s
    checks_succeeded...: 100.00% 2400 out of 2400
    checks_failed......: 0.00%   0 out of 2400

    ✓ status is 200
    ✓ response time < 500ms

    HTTP
    http_req_duration..............: avg=2.36ms min=750.63µs med=1.9ms max=34.64ms p(90)=3.21ms p(95)=3.88ms
      { expected_response:true }...: avg=2.36ms min=750.63µs med=1.9ms max=34.64ms p(90)=3.21ms p(95)=3.88ms
    http_req_failed................: 0.00%  0 out of 1200
    http_reqs......................: 1200   19.934779/s

    EXECUTION
    iteration_duration.............: avg=1s     min=1s       med=1s    max=1.03s   p(90)=1s     p(95)=1s    
    iterations.....................: 1200   19.934779/s
    vus............................: 20     min=20        max=20
    vus_max........................: 20     min=20        max=20

    NETWORK
    data_received..................: 2.7 MB 45 kB/s
    data_sent......................: 98 kB  1.6 kB/s




running (1m00.2s), 00/20 VUs, 1200 complete and 0 interrupted iterations
default ✓ [ 100% ] 20 VUs  1m0s


# Search products
  █ TOTAL RESULTS 

    checks_total.......: 2400    39.542971/s
    checks_succeeded...: 100.00% 2400 out of 2400
    checks_failed......: 0.00%   0 out of 2400

    ✓ status is 200
    ✓ response time < 700ms

    HTTP
    http_req_duration..............: avg=9.92ms min=3.39ms med=5.7ms max=167.05ms p(90)=11.26ms p(95)=18.3ms
      { expected_response:true }...: avg=9.92ms min=3.39ms med=5.7ms max=167.05ms p(90)=11.26ms p(95)=18.3ms
    http_req_failed................: 0.00%  0 out of 1200
    http_reqs......................: 1200   19.771485/s

    EXECUTION
    iteration_duration.............: avg=1.01s  min=1s     med=1s    max=1.17s    p(90)=1.01s   p(95)=1.01s 
    iterations.....................: 1200   19.771485/s
    vus............................: 20     min=20        max=20
    vus_max........................: 20     min=20        max=20

    NETWORK
    data_received..................: 404 kB 6.7 kB/s
    data_sent......................: 109 kB 1.8 kB/s




running (1m00.7s), 00/20 VUs, 1200 complete and 0 interrupted iterations
default ✓ [ 100% ] 20 VUs  1m0s



# Order Flow
  █ TOTAL RESULTS 

    checks_total.......: 1185    19.424786/s
    checks_succeeded...: 100.00% 1185 out of 1185
    checks_failed......: 0.00%   0 out of 1185

    ✓ login status is 200
    ✓ order created
    ✓ response time < 1000ms

    HTTP
    http_req_duration..............: avg=18.14ms min=9.5ms med=11.36ms max=459.06ms p(90)=16.17ms p(95)=33.11ms
      { expected_response:true }...: avg=18.14ms min=9.5ms med=11.36ms max=459.06ms p(90)=16.17ms p(95)=33.11ms
    http_req_failed................: 0.00%  0 out of 593
    http_reqs......................: 593    9.720589/s

    EXECUTION
    iteration_duration.............: avg=1.01s   min=1s    med=1.01s   max=1.46s    p(90)=1.01s   p(95)=1.03s  
    iterations.....................: 592    9.704197/s
    vus............................: 1      min=1        max=10
    vus_max........................: 10     min=10       max=10

    NETWORK
    data_received..................: 230 kB 3.8 kB/s
    data_sent......................: 247 kB 4.0 kB/s




running (1m01.0s), 00/10 VUs, 592 complete and 0 interrupted iterations
default ✓ [ 100% ] 10 VUs  1m0s



# Full Flow
  █ TOTAL RESULTS 

    checks_total.......: 1181    19.367479/s
    checks_succeeded...: 100.00% 1181 out of 1181
    checks_failed......: 0.00%   0 out of 1181

    ✓ login status is 200
    ✓ products status 200
    ✓ order status 201
    ✓ complete order 200
    ✓ notifications status 200

    HTTP
    http_req_duration..............: avg=7.57ms min=1.18ms med=9ms   max=62.02ms p(90)=12.38ms p(95)=14.15ms
      { expected_response:true }...: avg=7.57ms min=1.18ms med=9ms   max=62.02ms p(90)=12.38ms p(95)=14.15ms
    http_req_failed................: 0.00%  0 out of 1181
    http_reqs......................: 1181   19.367479/s

    EXECUTION
    iteration_duration.............: avg=1.03s  min=1.02s  med=1.02s max=1.07s   p(90)=1.03s   p(95)=1.05s  
    iterations.....................: 295    4.83777/s
    vus............................: 5      min=5         max=5
    vus_max........................: 5      min=5         max=5

    NETWORK
    data_received..................: 45 MB  732 kB/s
    data_sent......................: 450 kB 7.4 kB/s




running (1m01.0s), 0/5 VUs, 295 complete and 0 interrupted iterations
default ✓ [ 100% ] 5 VUs  1m0s


# Stress Test

  █ THRESHOLDS 

    http_req_duration
    ✗ 'p(95)<1000' p(95)=1.43s

    http_req_failed
    ✓ 'rate<0.05' rate=1.16%


  █ TOTAL RESULTS 

    checks_total.......: 110344 306.435137/s
    checks_succeeded...: 98.83% 109061 out of 110344
    checks_failed......: 1.16%  1283 out of 110344

    ✓ login status is 200
    ✓ products status 200
    ✓ search status 200
    ✗ order status 201
      ↳  96% — ✓ 21371 / ✗ 872
    ✓ notifications status 200
    ✗ complete order 200
      ↳  98% — ✓ 20960 / ✗ 411

    HTTP
    http_req_duration..............: avg=283.58ms min=1.09ms  med=48.21ms  max=5.98s p(90)=905.57ms p(95)=1.43s
      { expected_response:true }...: avg=281.88ms min=1.09ms  med=48.4ms   max=5.98s p(90)=907.92ms p(95)=1.42s
    http_req_failed................: 1.16%  1283 out of 110344
    http_reqs......................: 110344 306.435137/s

    EXECUTION
    iteration_duration.............: avg=1.41s    min=36.61ms med=972.78ms max=9.68s p(90)=3.3s     p(95)=4.24s
    iterations.....................: 22243  61.770796/s
    vus............................: 1      min=1              max=200
    vus_max........................: 200    min=200            max=200

    NETWORK
    data_received..................: 24 GB  67 MB/s
    data_sent......................: 42 MB  116 kB/s




running (6m00.1s), 000/200 VUs, 22243 complete and 0 interrupted iterations
default ✓ [ 100% ] 000/200 VUs  6m0s
time="2026-05-20T21:52:36Z" level=error msg="thresholds on metrics 'http_req_duration' have been crossed"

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