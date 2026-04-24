#!/usr/bin/env bash
# Seed data via API calls for Interactive Story App
# Usage: bash seed_data.sh [BASE_URL]
# Default BASE_URL: http://localhost:8080/api/v1

set -euo pipefail

BASE_URL="${1:-http://localhost:8080/api/v1}"
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
CYAN='\033[0;36m'
NC='\033[0m'

log() { echo -e "$1"; }

api() {
    local method="$1" path="$2"
    shift 2
    curl -s -X "$method" "$BASE_URL$path" \
        -H "Content-Type: application/json" \
        "$@"
}

log "\n${CYAN}========================================${NC}"
log "${CYAN}  Seed Data Injection${NC}"
log "${CYAN}========================================${NC}\n"

# ============================================================
# 1. Login as admin
# ============================================================
log "${YELLOW}[1/8] Login as admin...${NC}"
ADMIN_RESP=$(api POST /auth/login -d '{"username":"admin","password":"admin123"}')
ADMIN_TOKEN=$(echo "$ADMIN_RESP" | jq -r '.data.token')
if [ "$ADMIN_TOKEN" = "null" ] || [ -z "$ADMIN_TOKEN" ]; then
    log "${RED}Failed to login as admin${NC}"
    exit 1
fi
log "${GREEN}  OK — token: ${ADMIN_TOKEN:0:20}...${NC}"

AUTH=(-H "Authorization: Bearer $ADMIN_TOKEN")

# ============================================================
# 2. Create Story 1: 勇者传说
# ============================================================
log "${YELLOW}[2/8] Creating story: 勇者传说...${NC}"
STORY1=$(api POST /stories "${AUTH[@]}" -d '{
    "title": "勇者传说",
    "description": "你是一名勇敢的冒险者，踏入神秘森林，面对各种挑战。每一个选择都将决定你的命运——是获得圣剑成为英雄，还是迷失在黑暗中？"
}')
STORY1_ID=$(echo "$STORY1" | jq -r '.data.id')
log "${GREEN}  OK — story ID: $STORY1_ID${NC}"

# ============================================================
# 3. Build node graph for 勇者传说
# ============================================================
log "${YELLOW}[3/8] Building node graph for 勇者传说...${NC}"

GRAPH1=$(cat <<'JSONEOF'
{
  "nodes": [
    {
      "id": -1, "storyId": 0, "nodeKey": "start",
      "narrative": "你是一名勇敢的冒险者，站在神秘森林的入口。阳光透过茂密的树冠洒下斑驳的光影，远处传来奇异的声响。前方的路分成了两条——左边是一条铺满青苔的石板路，隐约可见一座古老建筑的轮廓；右边是一条蜿蜒的小径，地上有巨大的爪印。",
      "imageUrl": "", "imagePrompt": "A brave adventurer standing at the entrance of a mysterious forest, with two paths diverging ahead",
      "isRoot": true, "positionX": 100, "positionY": 200, "metadata": null
    },
    {
      "id": -2, "storyId": 0, "nodeKey": "forest_left",
      "narrative": "你选择了左边的石板路。道路两旁的古树似乎在低声交谈，空气中弥漫着淡淡的花香。走了约莫十分钟，一座被藤蔓缠绕的古老神殿出现在你面前。神殿的大门半开着，里面透出微弱的金色光芒。",
      "imageUrl": "", "imagePrompt": "An ancient temple covered in vines, with golden light glowing from within",
      "isRoot": false, "positionX": 300, "positionY": 100, "metadata": null
    },
    {
      "id": -3, "storyId": 0, "nodeKey": "forest_right",
      "narrative": "你选择了右边的小径。随着你深入，爪印变得越来越大。突然，你在一棵倒下的大树旁发现了一只受伤的银色小龙。它用哀伤的金色眼睛看着你，翅膀上有一道深深的伤口。",
      "imageUrl": "", "imagePrompt": "An injured silver baby dragon with golden eyes, sitting beside a fallen tree",
      "isRoot": false, "positionX": 300, "positionY": 300, "metadata": null
    },
    {
      "id": -4, "storyId": 0, "nodeKey": "temple",
      "narrative": "你推开神殿的大门，走入其中。在神殿的最深处，一把闪耀着神圣光芒的宝剑插在石台上。你小心翼翼地拔出宝剑——传说中的圣剑！一股温暖的力量流遍全身，你感受到自己已经成为了真正的英雄。[GOOD]",
      "imageUrl": "", "imagePrompt": "A glowing holy sword on a stone pedestal inside an ancient temple",
      "isRoot": false, "positionX": 500, "positionY": 50, "metadata": {"ending_type": "good"}
    },
    {
      "id": -5, "storyId": 0, "nodeKey": "forest_deep",
      "narrative": "你没有进入神殿，而是继续沿着小路深入森林。树木越来越密集，光线越来越暗。渐渐地，你发现自己迷失了方向。无论怎么走，似乎都在原地打转。最终，你精疲力竭地坐了下来，接受了自己的命运——成为一个永远困在森林中的游魂。[NEUTRAL]",
      "imageUrl": "", "imagePrompt": "A lost traveler sitting hopelessly in a dark dense forest",
      "isRoot": false, "positionX": 500, "positionY": 150, "metadata": {"ending_type": "neutral"}
    },
    {
      "id": -6, "storyId": 0, "nodeKey": "dragon_friend",
      "narrative": "你轻轻地为小龙包扎伤口，从背包里取出食物喂给它。小龙感激地舔了舔你的手。在你的悉心照料下，它的伤口很快痊愈了。作为回报，小龙成为了你忠实的伙伴。从此，你和银龙一起踏上了更多的冒险旅程。[GOOD]",
      "imageUrl": "", "imagePrompt": "A happy adventurer with a healed silver dragon as companion, sunny forest clearing",
      "isRoot": false, "positionX": 500, "positionY": 250, "metadata": {"ending_type": "good"}
    },
    {
      "id": -7, "storyId": 0, "nodeKey": "dragon_fight",
      "narrative": "你以为这是一只危险的野兽，拔出武器向小龙发起攻击。但即使受伤，小龙依然拥有可怕的力量。它喷出一道炽热的火焰，你勉强躲过，但衣服被烧焦了。你狼狈地逃出了森林，再也不敢回来。[BAD]",
      "imageUrl": "", "imagePrompt": "An adventurer fleeing from dragon fire in a forest",
      "isRoot": false, "positionX": 500, "positionY": 350, "metadata": {"ending_type": "bad"}
    }
  ],
  "choices": [
    {"id": 0, "storyId": 0, "fromNodeId": -1, "toNodeId": -2, "choiceText": "走左边的石板路，探索古建筑", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -1, "toNodeId": -3, "choiceText": "走右边的小径，跟随爪印", "sortOrder": 1},
    {"id": 0, "storyId": 0, "fromNodeId": -2, "toNodeId": -4, "choiceText": "进入神殿一探究竟", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -2, "toNodeId": -5, "choiceText": "忽略神殿，继续深入森林", "sortOrder": 1},
    {"id": 0, "storyId": 0, "fromNodeId": -3, "toNodeId": -6, "choiceText": "帮助受伤的小龙", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -3, "toNodeId": -7, "choiceText": "攻击这只不明生物", "sortOrder": 1}
  ]
}
JSONEOF
)
GRAPH1=$(echo "$GRAPH1" | jq --argjson sid "$STORY1_ID" '.nodes |= map(.storyId = $sid) | .choices |= map(.storyId = $sid)')

GRAPH1_RESP=$(api PUT "/stories/$STORY1_ID/nodes" "${AUTH[@]}" -d "$GRAPH1")
log "${GREEN}  OK — 7 nodes, 6 choices${NC}"

# Publish story 1
api PUT "/stories/$STORY1_ID" "${AUTH[@]}" -d '{"status":"published"}' > /dev/null
log "${GREEN}  Published 勇者传说${NC}"

# ============================================================
# 4. Create Story 2: 星际迷航
# ============================================================
log "${YELLOW}[4/8] Creating story: 星际迷航...${NC}"
STORY2=$(api POST /stories "${AUTH[@]}" -d '{
    "title": "星际迷航",
    "description": "你是银河探索号的船长，在未知星域发现了一个神秘信号。你的决定将影响整个船员的命运。"
}')
STORY2_ID=$(echo "$STORY2" | jq -r '.data.id')
log "${GREEN}  OK — story ID: $STORY2_ID${NC}"

GRAPH2=$(cat <<'JSONEOF'
{
  "nodes": [
    {
      "id": -1, "storyId": 0, "nodeKey": "bridge",
      "narrative": "你是银河探索号的船长。正在例行巡航时，传感器突然检测到一段来自未知星域的神秘信号。信号似乎携带着某种信息……大副转向你等待指令。",
      "imageUrl": "", "imagePrompt": "A spaceship bridge with a captain looking at a star map showing an unknown signal",
      "isRoot": true, "positionX": 100, "positionY": 200, "metadata": null
    },
    {
      "id": -2, "storyId": 0, "nodeKey": "investigate",
      "narrative": "你决定追踪信号源。经过三天的航行，你们来到了一个从未被发现的星系。在第三颗行星的轨道上，漂浮着一座古老的外星空间站。它似乎已经废弃了很久，但信号就是从那里发出的。",
      "imageUrl": "", "imagePrompt": "An ancient alien space station orbiting a planet in an undiscovered star system",
      "isRoot": false, "positionX": 300, "positionY": 100, "metadata": null
    },
    {
      "id": -3, "storyId": 0, "nodeKey": "ignore",
      "narrative": "你决定忽略信号，继续原定航线。三个月后，你听说另一艘飞船在那片星域失踪了。你时常在深夜想起那个决定——如果当时你去了，结局会不会不同？[NEUTRAL]",
      "imageUrl": "", "imagePrompt": "A captain staring out a window at stars, looking pensive",
      "isRoot": false, "positionX": 300, "positionY": 300, "metadata": {"ending_type": "neutral"}
    },
    {
      "id": -4, "storyId": 0, "nodeKey": "dock",
      "narrative": "你下令对接空间站。登上空间站后，你们发现了一个保存完好的数据库——里面记录了一个灭绝文明的所有知识。这些技术将人类的太空旅行能力推进了数百年！[GOOD]",
      "imageUrl": "", "imagePrompt": "Astronauts discovering a glowing alien database in an ancient space station",
      "isRoot": false, "positionX": 500, "positionY": 50, "metadata": {"ending_type": "good"}
    },
    {
      "id": -5, "storyId": 0, "nodeKey": "probe",
      "narrative": "你谨慎地派出探测器先行侦查。探测器传回数据显示空间站内有未知能量反应。你决定不冒险，带着数据返回联邦总部。虽然没有获得重大发现，但你和船员都平安归来。[NEUTRAL]",
      "imageUrl": "", "imagePrompt": "A probe approaching an alien space station while a ship watches from a safe distance",
      "isRoot": false, "positionX": 500, "positionY": 150, "metadata": {"ending_type": "neutral"}
    }
  ],
  "choices": [
    {"id": 0, "storyId": 0, "fromNodeId": -1, "toNodeId": -2, "choiceText": "追踪神秘信号", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -1, "toNodeId": -3, "choiceText": "忽略信号，继续巡航", "sortOrder": 1},
    {"id": 0, "storyId": 0, "fromNodeId": -2, "toNodeId": -4, "choiceText": "对接空间站，派出登陆队", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -2, "toNodeId": -5, "choiceText": "先派探测器侦查", "sortOrder": 1}
  ]
}
JSONEOF
)
GRAPH2=$(echo "$GRAPH2" | jq --argjson sid "$STORY2_ID" '.nodes |= map(.storyId = $sid) | .choices |= map(.storyId = $sid)')

api PUT "/stories/$STORY2_ID/nodes" "${AUTH[@]}" -d "$GRAPH2" > /dev/null
api PUT "/stories/$STORY2_ID" "${AUTH[@]}" -d '{"status":"published"}' > /dev/null
log "${GREEN}  OK — 5 nodes, 4 choices, published${NC}"

# ============================================================
# 5. Register reader user
# ============================================================
log "${YELLOW}[5/8] Registering reader user...${NC}"
READER_RESP=$(api POST /auth/register -d '{"username":"reader1","password":"reader123"}')
READER_TOKEN=$(echo "$READER_RESP" | jq -r '.data.token')
if [ "$READER_TOKEN" = "null" ]; then
    # Maybe already exists, try login
    READER_RESP=$(api POST /auth/login -d '{"username":"reader1","password":"reader123"}')
    READER_TOKEN=$(echo "$READER_RESP" | jq -r '.data.token')
fi
log "${GREEN}  OK — reader1 registered${NC}"

# ============================================================
# 6. Play through 勇者传说 (good ending)
# ============================================================
log "${YELLOW}[6/8] Playing through 勇者传说 (good ending)...${NC}"

# Start session
PLAY1=$(api POST "/play/start/$STORY1_ID")
SESSION1_ID=$(echo "$PLAY1" | jq -r '.data.session.id')
NODE_KEY=$(echo "$PLAY1" | jq -r '.data.currentNode.nodeKey')
log "  Started session $SESSION1_ID at node '$NODE_KEY'"

# Choice 1: 走左边
CHOICE_LEFT=$(echo "$PLAY1" | jq -r '.data.choices[] | select(.choiceText | contains("左边")) | .id')
PLAY2=$(api POST "/play/session/$SESSION1_ID/choice" -d "{\"choiceId\": $CHOICE_LEFT}")
NODE_KEY=$(echo "$PLAY2" | jq -r '.data.currentNode.nodeKey')
log "  Chose '走左边石板路' → node '$NODE_KEY'"

# Choice 2: 进入神殿 (use startswith to avoid matching "忽略神殿")
CHOICE_TEMPLE=$(echo "$PLAY2" | jq -r '.data.choices[] | select(.choiceText | startswith("进入神殿")) | .id')
PLAY3=$(api POST "/play/session/$SESSION1_ID/choice" -d "{\"choiceId\": $CHOICE_TEMPLE}")
ENDING=$(echo "$PLAY3" | jq -r '.data.endingType // "null"')
IS_COMPLETE=$(echo "$PLAY3" | jq -r '.data.isComplete // "null"')
log "  Chose '进入神殿' → ending: $ENDING (complete: $IS_COMPLETE)"

# ============================================================
# 7. Play through bad ending too
# ============================================================
log "${YELLOW}[7/8] Playing through 勇者传说 (bad ending)...${NC}"

PLAY_BAD1=$(api POST "/play/start/$STORY1_ID")
SESSION2_ID=$(echo "$PLAY_BAD1" | jq -r '.data.session.id')

CHOICE_RIGHT=$(echo "$PLAY_BAD1" | jq -r '.data.choices[] | select(.choiceText | contains("右边")) | .id')
PLAY_BAD2=$(api POST "/play/session/$SESSION2_ID/choice" -d "{\"choiceId\": $CHOICE_RIGHT}")

CHOICE_ATTACK=$(echo "$PLAY_BAD2" | jq -r '.data.choices[] | select(.choiceText | contains("攻击")) | .id')
PLAY_BAD3=$(api POST "/play/session/$SESSION2_ID/choice" -d "{\"choiceId\": $CHOICE_ATTACK}")
ENDING=$(echo "$PLAY_BAD3" | jq -r '.data.endingType // "null"')
log "  Bad ending reached: $ENDING"

# ============================================================
# 8. Fetch comic data
# ============================================================
log "${YELLOW}[8/8] Fetching comic data...${NC}"

COMIC=$(api GET "/play/session/$SESSION1_ID/comic")
PANEL_COUNT=$(echo "$COMIC" | jq -r '.data.panels | length')
COMIC_TITLE=$(echo "$COMIC" | jq -r '.data.storyTitle')
log "  Comic: '$COMIC_TITLE' — $PANEL_COUNT panels"

# ============================================================
# Summary
# ============================================================
log "\n${CYAN}========================================${NC}"
log "${CYAN}  Seed Data Summary${NC}"
log "${CYAN}========================================${NC}"
log "Stories created:"
log "  1. 勇者传说 (ID: $STORY1_ID) — 7 nodes, 6 choices, published"
log "  2. 星际迷航 (ID: $STORY2_ID) — 5 nodes, 4 choices, published"
log "Users:"
log "  - admin / admin123 (admin role)"
log "  - reader1 / reader123 (reader role)"
log "Play sessions:"
log "  - Session $SESSION1_ID: 勇者传说 → good ending (圣剑)"
log "  - Session $SESSION2_ID: 勇者传说 → bad ending (火焰击退)"
log "Comic: $PANEL_COUNT panels ready for session $SESSION1_ID"
log "\n${GREEN}Done!${NC}"
