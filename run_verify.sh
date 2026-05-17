#!/bin/bash
OUTPUT="/Users/leiwenbo/Desktop-duplicate/Workspace/docker-eye/verify_results.txt"

# Kill old processes
lsof -i :3000 | grep LISTEN | awk '{print $2}' | xargs kill 2>/dev/null
sleep 1

echo "=== Starting Go server ===" > "$OUTPUT"

# Try to build first
cd /Users/leiwenbo/Desktop-duplicate/Workspace/docker-eye/server
go build -o docker-eye-test . 2>> "$OUTPUT"
BUILD_EXIT=$?
echo "Build exit code: $BUILD_EXIT" >> "$OUTPUT"

if [ $BUILD_EXIT -ne 0 ]; then
    echo "BUILD FAILED" >> "$OUTPUT"
    exit 1
fi

# Start server in background
./docker-eye-test &
SERVER_PID=$!
echo "Server PID: $SERVER_PID" >> "$OUTPUT"

# Wait for server to start
sleep 5

# Verify page accessible
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:3000/)
echo "Page HTTP code: $HTTP_CODE" >> "$OUTPUT"

# Verify timestamps
echo "=== 1m metrics ===" >> "$OUTPUT"
curl -s 'http://localhost:3000/api/metrics/system?range=1m' | python3 -c "import sys,json; d=json.load(sys.stdin); ts=d.get('timestamps',d.get('time',[])); print('1m points:', len(ts))" >> "$OUTPUT" 2>&1

echo "=== 1h metrics ===" >> "$OUTPUT"
curl -s 'http://localhost:3000/api/metrics/system?range=1h' | python3 -c "import sys,json; d=json.load(sys.stdin); ts=d.get('timestamps',d.get('time',[])); print('1h points:', len(ts))" >> "$OUTPUT" 2>&1

# Verify disks
echo "=== Disk API ===" >> "$OUTPUT"
curl -s http://localhost:3000/api/system/disks | python3 -c "
import sys,json
d=json.load(sys.stdin)
disks = d.get('disks', d) if isinstance(d, dict) else d
print('Disk count:', len(disks))
for x in disks:
    print(f'  {x.get(\"device\",\"?\")} {x.get(\"mountpoint\",\"?\")} {x.get(\"usedPercent\",0):.1f}%')
" >> "$OUTPUT" 2>&1

# Cleanup
kill $SERVER_PID 2>/dev/null

echo "=== DONE ===" >> "$OUTPUT"
