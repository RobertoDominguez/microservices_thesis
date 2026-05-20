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