#!/bin/bash
echo "=== Health ==="
curl -s http://127.0.0.1:8000/health | python3 -m json.tool
echo "=== Anomaly ==="
curl -s 'http://127.0.0.1:8000/api/anomaly/detect?values=100,200,300,500,101,99' | python3 -c 'import sys,json; d=json.load(sys.stdin); print("Anomalies:", d.get("count"))'
echo "=== Efficiency ==="
curl -s -X POST http://127.0.0.1:8000/api/efficiency/score -H 'Content-Type: application/json' -d '[{"line_name":"A","device_count":8,"peak_hour_ratio":0.4,"avg_load":180},{"line_name":"B","device_count":6,"peak_hour_ratio":0.5,"avg_load":220}]' | python3 -c 'import sys,json; d=json.load(sys.stdin); print("Efficiency:", d.get("lines"))'