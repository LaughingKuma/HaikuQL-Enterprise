#!/bin/bash

# HaikuQL Enterprise Demonstration Script
# Showcases SQL-to-haiku transformation capabilities

set -e

API_URL="http://localhost:8000"
BOLD='\033[1m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
NC='\033[0m' # No Color

echo -e "${BOLD}HaikuQL Enterprise Demonstration${NC}"
echo "=========================================="
echo

# Check if API is available
echo -e "${BLUE}Checking API availability...${NC}"
if ! curl -s "$API_URL/health" > /dev/null; then
    echo "ERROR: API Gateway not available at $API_URL"
    echo "Please run: make up"
    exit 1
fi
echo -e "${GREEN}SUCCESS: API Gateway is operational${NC}"
echo

# Demo queries with different themes
declare -a DEMO_QUERIES=(
    "SELECT count(*) FROM users"
    "INSERT INTO orders VALUES (1, 'product')"
    "UPDATE inventory SET quantity = 100"
    "DELETE FROM temp_table WHERE expired = true"
    "SELECT avg(price) FROM products GROUP BY category"
)

declare -a THEMES=("seas" "stars" "silos")

echo -e "${BOLD}Enterprise SQL-to-Haiku Demonstrations:${NC}"
echo

for i in "${!DEMO_QUERIES[@]}"; do
    query="${DEMO_QUERIES[$i]}"
    theme="${THEMES[$((i % 3))]}"
    
    echo -e "${PURPLE}Query $((i + 1)):${NC} $query"
    echo -e "${BLUE}Theme:${NC} $theme"
    
    # Make API call
    response=$(curl -s -X POST "$API_URL/v1/haiku" \
        -H "Content-Type: application/json" \
        -d "{\"sql\": \"$query\", \"theme\": \"$theme\"}")
    
    if [ $? -eq 0 ]; then
        # Parse and display haiku
        haiku=$(echo "$response" | python3 -c "
import sys, json
try:
    data = json.load(sys.stdin)
    for line in data['haiku']:
        print('  ' + line)
    print(f'  [{data[\"syllables\"][0]}-{data[\"syllables\"][1]}-{data[\"syllables\"][2]} syllables, {data[\"processing_time_ms\"]}ms]')
except Exception as e:
    print('  Error parsing response')
")
        echo -e "${GREEN}Haiku:${NC}"
        echo "$haiku"
    else
        echo "ERROR: Failed to generate haiku"
    fi
    
    echo
    sleep 1
done

echo -e "${BOLD}Performance Metrics Available:${NC}"
echo "Prometheus: http://localhost:9090"
echo "Grafana: http://localhost:3000 (admin/haikuql123)"
echo "Tempo: http://localhost:3200"
echo

echo -e "${GREEN}HaikuQL Enterprise demonstration complete.${NC}"
echo "The poetry of data transformation awaits your queries."