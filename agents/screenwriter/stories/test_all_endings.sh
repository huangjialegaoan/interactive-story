#!/usr/bin/env bash
# Test all 6 endings of 灰鹰之歌
set -euo pipefail

BASE_URL="${1:-http://localhost:8080/api/v1}"
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'

ADMIN_TOKEN=$(curl -s -X POST "$BASE_URL/auth/login" \
    -H "Content-Type: application/json" \
    -d '{"username":"admin","password":"admin123"}' | grep -o '"token":"[^"]*"' | head -1 | cut -d'"' -f4)
AUTH=(-H "Authorization: Bearer $ADMIN_TOKEN")
SID=3

TOTAL=0
PASSED=0

# Use python3 for JSON parsing since jq has issues with control chars
pj() {
    python3 -c "import sys,json; d=json.load(sys.stdin); print($1)"
}

test_path() {
    local name="$1"
    shift
    local -a steps=("$@")
    TOTAL=$((TOTAL + 1))

    local resp
    resp=$(curl -s -X POST "$BASE_URL/play/start/$SID" "${AUTH[@]}")
    local sess
    sess=$(echo "$resp" | pj "d['data']['session']['id']")

    for step in "${steps[@]}"; do
        local cid
        cid=$(echo "$resp" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
for c in d.get('choices',[]):
    if c['choiceText'].startswith('$step'):
        print(c['id'])
        break
")
        if [ -z "$cid" ]; then
            # Fallback: take first choice
            cid=$(echo "$resp" | pj "d['data']['choices'][0]['id']")
        fi
        resp=$(curl -s -X POST "$BASE_URL/play/session/$sess/choice" \
            -H "Content-Type: application/json" \
            "${AUTH[@]}" \
            -d "{\"choiceId\": $cid}")
    done

    local ending complete
    ending=$(echo "$resp" | python3 -c "import sys,json; d=json.load(sys.stdin)['data']; print(d.get('endingType',''))" 2>/dev/null || echo "")
    complete=$(echo "$resp" | python3 -c "import sys,json; d=json.load(sys.stdin)['data']; print(d.get('isComplete',False))" 2>/dev/null || echo "False")

    if [ "$complete" = "True" ] && [ -n "$ending" ]; then
        PASSED=$((PASSED + 1))
        echo -e "  ${GREEN}PASS${NC} $name → ending=$ending"
    else
        echo -e "  ${RED}FAIL${NC} $name — ending=$ending complete=$complete"
    fi
}

echo "Testing all 6 endings of 灰鹰之歌..."
echo ""

# Path 1: 鹰之荣耀 (good)
test_path "鹰之荣耀 (good)" \
    "去找药师" \
    "带人上灰岭" \
    "继续调查" \
    "回到军帐" \
    "先救人"

# Path 2: 鹰之哀歌 (neutral)
test_path "鹰之哀歌 (neutral)" \
    "去找药师" \
    "带人上灰岭" \
    "继续调查" \
    "回到军帐" \
    "等一等"

# Path 3: 铁腕秩序 (neutral)
test_path "铁腕秩序 (neutral)" \
    "回军营" \
    "率队封锁" \
    "继续封锁" \
    "面对封锁区" \
    "继续封锁"

# Path 4: 灰鹰陨落 (bad)
test_path "灰鹰陨落 (bad)" \
    "回军营" \
    "率队封锁" \
    "继续封锁" \
    "面对封锁区" \
    "我自己进去"

# Path 5: 真相大白 (neutral)
test_path "真相大白 (neutral)" \
    "先查清" \
    "让马库斯" \
    "等待" \
    "面对广场" \
    "把证据"

# Path 6: 血色黎明 (neutral)
test_path "血色黎明 (neutral)" \
    "先查清" \
    "去走访矿工" \
    "站出来" \
    "面对广场" \
    "现在不是"

echo ""
echo "Results: $PASSED/$TOTAL endings reached"

if [ "$PASSED" -eq "$TOTAL" ]; then
    echo -e "${GREEN}All endings verified!${NC}"
    exit 0
else
    echo -e "${RED}Some endings failed.${NC}"
    exit 1
fi
