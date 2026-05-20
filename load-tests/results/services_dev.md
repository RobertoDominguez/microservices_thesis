# Services DEV

# Products Read
  █ TOTAL RESULTS 

    checks_total.......: 2400    39.882099/s
    checks_succeeded...: 100.00% 2400 out of 2400
    checks_failed......: 0.00%   0 out of 2400

    ✓ status is 200
    ✓ response time < 500ms

    HTTP
    http_req_duration..............: avg=2.03ms min=796.5µs med=1.58ms max=35.2ms p(90)=2.47ms p(95)=2.83ms
      { expected_response:true }...: avg=2.03ms min=796.5µs med=1.58ms max=35.2ms p(90)=2.47ms p(95)=2.83ms
    http_req_failed................: 0.00%  0 out of 1200
    http_reqs......................: 1200   19.94105/s

    EXECUTION
    iteration_duration.............: avg=1s     min=1s      med=1s     max=1.03s  p(90)=1s     p(95)=1s    
    iterations.....................: 1200   19.94105/s
    vus............................: 20     min=20        max=20
    vus_max........................: 20     min=20        max=20

    NETWORK
    data_received..................: 2.7 MB 45 kB/s
    data_sent......................: 98 kB  1.6 kB/s




running (1m00.2s), 00/20 VUs, 1200 complete and 0 interrupted iterations
default ✓ [ 100% ] 20 VUs  1m0s



# Search products
  █ TOTAL RESULTS 

    checks_total.......: 2400    39.575582/s
    checks_succeeded...: 100.00% 2400 out of 2400
    checks_failed......: 0.00%   0 out of 2400

    ✓ status is 200
    ✓ response time < 700ms

    HTTP
    http_req_duration..............: avg=8.39ms min=3.51ms med=5.12ms max=138.05ms p(90)=8.7ms p(95)=16.2ms
      { expected_response:true }...: avg=8.39ms min=3.51ms med=5.12ms max=138.05ms p(90)=8.7ms p(95)=16.2ms
    http_req_failed................: 0.00%  0 out of 1200
    http_reqs......................: 1200   19.787791/s

    EXECUTION
    iteration_duration.............: avg=1s     min=1s     med=1s     max=1.14s    p(90)=1s    p(95)=1.01s 
    iterations.....................: 1200   19.787791/s
    vus............................: 20     min=20        max=20
    vus_max........................: 20     min=20        max=20

    NETWORK
    data_received..................: 407 kB 6.7 kB/s
    data_sent......................: 109 kB 1.8 kB/s




running (1m00.6s), 00/20 VUs, 1200 complete and 0 interrupted iterations
default ✓ [ 100% ] 20 VUs  1m0s



# Order Flow
  █ TOTAL RESULTS 

    checks_total.......: 1061   17.494527/s
    checks_succeeded...: 97.17% 1031 out of 1061
    checks_failed......: 2.82%  30 out of 1061

    ✓ login status is 200
    ✗ order created
      ↳  98% — ✓ 520 / ✗ 10
    ✗ response time < 1000ms
      ↳  96% — ✓ 510 / ✗ 20

    HTTP
    http_req_duration..............: avg=141.63ms min=6.34ms med=8.01ms max=5.02s p(90)=11.53ms p(95)=25.11ms
      { expected_response:true }...: avg=47.95ms  min=6.34ms med=7.98ms max=2.05s p(90)=10.72ms p(95)=17.82ms
    http_req_failed................: 1.88%  10 out of 531
    http_reqs......................: 531    8.755508/s

    EXECUTION
    iteration_duration.............: avg=1.14s    min=1s     med=1s     max=6.02s p(90)=1.01s   p(95)=1.02s  
    iterations.....................: 530    8.739019/s
    vus............................: 10     min=10        max=10
    vus_max........................: 10     min=10        max=10

    NETWORK
    data_received..................: 205 kB 3.4 kB/s
    data_sent......................: 221 kB 3.6 kB/s




running (1m00.6s), 00/10 VUs, 530 complete and 0 interrupted iterations
default ✓ [ 100% ] 10 VUs  1m0s



# Full Flow
  █ TOTAL RESULTS 

    checks_total.......: 1181    19.503729/s
    checks_succeeded...: 100.00% 1181 out of 1181
    checks_failed......: 0.00%   0 out of 1181

    ✓ login status is 200
    ✓ products status 200
    ✓ order status 201
    ✓ complete order 200
    ✓ notifications status 200

    HTTP
    http_req_duration..............: avg=5.82ms min=1.12ms med=6.4ms max=58.92ms p(90)=8.8ms p(95)=10.4ms
      { expected_response:true }...: avg=5.82ms min=1.12ms med=6.4ms max=58.92ms p(90)=8.8ms p(95)=10.4ms
    http_req_failed................: 0.00%  0 out of 1181
    http_reqs......................: 1181   19.503729/s

    EXECUTION
    iteration_duration.............: avg=1.02s  min=1.01s  med=1.02s max=1.09s   p(90)=1.02s p(95)=1.03s 
    iterations.....................: 295    4.871804/s
    vus............................: 5      min=5         max=5
    vus_max........................: 5      min=5         max=5

    NETWORK
    data_received..................: 41 MB  678 kB/s
    data_sent......................: 450 kB 7.4 kB/s




running (1m00.6s), 0/5 VUs, 295 complete and 0 interrupted iterations
default ✓ [ 100% ] 5 VUs  1m0s


