#!/usr/bin/env bash
# Seed script for 灰鹰之歌 (The Gray Hawk's Ballad)
# A Witcher3-style branching story with no clear right answers
# Usage: bash seed_gray_hawk.sh [BASE_URL]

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
log "${CYAN}  灰鹰之歌 — 种子数据注入${NC}"
log "${CYAN}========================================${NC}\n"

# ============================================================
# 1. Login
# ============================================================
log "${YELLOW}[1/4] Login as admin...${NC}"
ADMIN_RESP=$(api POST /auth/login -d '{"username":"admin","password":"admin123"}')
ADMIN_TOKEN=$(echo "$ADMIN_RESP" | jq -r '.data.token')
AUTH=(-H "Authorization: Bearer $ADMIN_TOKEN")
log "${GREEN}  OK${NC}"

# ============================================================
# 2. Create Story
# ============================================================
log "${YELLOW}[2/4] Creating story: 灰鹰之歌...${NC}"
STORY=$(api POST /stories "${AUTH[@]}" -d '{
    "title": "灰鹰之歌",
    "description": "鹰盾王国边境，瘟疫蔓延。你是灰鹰骑士团的老兵——雷恩上尉。在信息不完整、时间紧迫的情况下，你必须做出抉择。每个选择都有代价，没有英雄，只有幸存者。"
}')
STORY_ID=$(echo "$STORY" | jq -r '.data.id')
log "${GREEN}  OK — story ID: $STORY_ID${NC}"

# ============================================================
# 3. Build Node Graph (16 nodes, 18 choices, 6 endings)
# ============================================================
log "${YELLOW}[3/4] Building story graph...${NC}"

GRAPH=$(cat <<'JSONEOF'
{
  "nodes": [
    {
      "id": -1, "storyId": 0, "nodeKey": "start",
      "narrative": "十一月的第三周，石桥镇的第一例死亡出现了。\n\n矿工老汤姆在咳血三天后死在镇口，他的眼睛泛着不正常的灰蓝色。镇上的马库斯医生从未见过这种症状。一周内，已有十七人染病，三人死亡。\n\n你的副手多里安冲进军帐：\"长官，镇议会要求立即见你。\"\n\n你放下手中那份写了一半的增援申请——上级的回复至少还要两周。两周后，石桥镇可能已经不存在了。",
      "imageUrl": "", "imagePrompt": "A gray stone bridge town in winter, smoke rising from chimbers, a military camp outside the walls",
      "isRoot": true, "positionX": 100, "positionY": 200, "metadata": null
    },
    {
      "id": -2, "storyId": 0, "nodeKey": "seek_healer",
      "narrative": "你找到了药师艾拉。她正在临时搭建的隔离棚里照料病人，黑眼圈深得像被人打过。\n\n\"上尉，我需要上山采药。灰岭有一种叫月根的草药，对抑制高热有奇效。但山路被初雪封了，我一个人上不去。\"\n\n她顿了顿：\"还有……格雷格的药铺里存着大量月根干品。但他开的价，整个镇子加起来都付不起。\"\n\n艾拉抬头看你，眼神疲惫但坚定：\"你打算怎么做？\"",
      "imageUrl": "", "imagePrompt": "A tired young woman herbalist in a makeshift tent with sick patients",
      "isRoot": false, "positionX": 300, "positionY": 100, "metadata": null
    },
    {
      "id": -3, "storyId": 0, "nodeKey": "military_aid",
      "narrative": "你回到军营召集军官。十二名灰鹰骑士围坐在作战地图前——地图上标注的不是敌军位置，而是瘟疫扩散的区域。\n\n\"我们有两种选择，\"你指着地图，\"一、分出一半兵力封锁疫区，切断传播路径。二、我亲自带精锐深入矿区，找出瘟疫源头。\"\n\n多里安皱眉：\"封锁意味着把没感染的人也关在里面。深入矿区……万一您回不来，谁来指挥？\"\n\n一名老兵低声说：\"上尉，矿工那边传来消息，说他们已经有人在组织逃亡了。\"",
      "imageUrl": "", "imagePrompt": "Military officers gathered around a map in a war tent, candlelight",
      "isRoot": false, "positionX": 300, "positionY": 200, "metadata": null
    },
    {
      "id": -4, "storyId": 0, "nodeKey": "investigate",
      "narrative": "你决定先弄清楚瘟疫的来源。马库斯医生带你去了停尸房——一间改造的酒窖，冷得像冰窟。\n\n\"你看这里，\"老医生举起一具尸检中的手臂，\"血管呈灰色，不是黑色。这不是黑死病，也不是任何我知道的自然疾病。\"\n\n他压低声音：\"我当了四十年医生。这东西……不像是从地里长出来的。更像是被人调制出来的。\"\n\n外面传来吵闹声。矿工代表带着一群人围住了停尸房：\"骑士大人！你们到底什么时候给个说法？\"",
      "imageUrl": "", "imagePrompt": "An old doctor performing an autopsy in a cold cellar, candlelight, grim atmosphere",
      "isRoot": false, "positionX": 300, "positionY": 300, "metadata": null
    },
    {
      "id": -5, "storyId": 0, "nodeKey": "climb_mountain",
      "narrative": "你带了四名士兵和艾拉一起攀登灰岭。十一月的山路确实难走，但艾拉的脚力比你预想的要好。\n\n\"我从小在山里长大，\"她喘着气说，\"格雷格以前也是。我们是邻居。后来他发现了药材的商机……\"\n\n第三天傍晚，你们找到了月根的生长地——但情况不对。大片的月根已经枯死，根部发黑，和染病者的症状惊人地相似。\n\n艾拉蹲下去检查土壤，脸色变了：\"这不是自然枯死。有人在这里倾倒了什么东西。\"",
      "imageUrl": "", "imagePrompt": "Mountain path in early winter, a small group climbing through snow, medicinal herbs visible",
      "isRoot": false, "positionX": 500, "positionY": 50, "metadata": null
    },
    {
      "id": -6, "storyId": 0, "nodeKey": "threaten_merchant",
      "narrative": "你带了两名士兵直接走进格雷格的药铺。商人正在算账，看到你的表情后，脸上的笑容僵住了。\n\n\"上尉，什么风把您——\"\n\n\"瘟疫的风，\"你打断他，\"你的月根，现在归军队征用。\"\n\n格雷格的脸色变了：\"那些药材值五百金币！我可以半价——\"\n\n\"不是商量，\"你说，\"但如果我强制征用，消息传出去，整个王国的药材商都会知道——石桥镇的军队会强征私人财产。以后没人会给这里送药了。\"\n\n格雷格盯着你，忽然笑了：\"上尉，你是个聪明人。我们谈谈条件？\"",
      "imageUrl": "", "imagePrompt": "Interior of a wealthy merchant's apothysary, shelves of herbs and bottles, tense confrontation",
      "isRoot": false, "positionX": 500, "positionY": 120, "metadata": null
    },
    {
      "id": -7, "storyId": 0, "nodeKey": "quarantine",
      "narrative": "你下令封锁了矿区和周围的三条通路。灰鹰骑士们在初雪中设立了路障，火把照亮了简陋的栅栏。\n\n第一晚，你听到栅栏那边传来哭声。一个女人抱着孩子求士兵放她们过去——她说孩子没有生病，只是咳嗽。\n\n多里安来报告：\"长官，封锁区里还有大约三百人。粮食只够三天。另外……有两户人家试图翻山逃跑，被我们的人发现了。\"\n\n他看着你：\"怎么处置？\"",
      "imageUrl": "", "imagePrompt": "Military quarantine checkpoint in snow, torches, wooden barricades, crying civilians on the other side",
      "isRoot": false, "positionX": 500, "positionY": 200, "metadata": null
    },
    {
      "id": -8, "storyId": 0, "nodeKey": "enter_quarantine",
      "narrative": "你没有等增援，独自走进了疫区。\n\n街道空荡荡的，偶尔有窗帘掀开又迅速合上。你找到了矿工代表的住处——一间用矿石废料垒起来的石屋。\n\n他看到你时并不惊讶：\"我就知道你会来。\"\n\n他给你看了一块灰色的石头：\"这是矿井最深处发现的。我们叫它灰泪。矿主说这东西值大钱，让我们偷偷开采。但从三个月前开始，接触灰泪的人就开始生病。\"\n\n他盯着你：\"矿主死了。他死前说过一句话——'这不是我们的主意。是城里的人让我们干的。'\"",
      "imageUrl": "", "imagePrompt": "A lone knight walking through an empty plague-quarantined street, curtains drawn, eerie silence",
      "isRoot": false, "positionX": 500, "positionY": 280, "metadata": null
    },
    {
      "id": -9, "storyId": 0, "nodeKey": "autopsy",
      "narrative": "你让马库斯医生继续尸检。三天后，他带着一份详细报告找到了你。\n\n\"这种灰色不是疾病本身的颜色，\"他说，\"是一种矿物粉末沉积在血管里。它会缓慢释放毒素，破坏肺部组织。\"\n\n他摊开一张纸：\"关键是——这种矿物不会自然出现在人体内。一定是通过食物或饮水进入的。\"\n\n你猛然想起：石桥镇的水源来自矿区方向的溪流。\n\n马库斯点头：\"你想到了。但这仍然不能解释——为什么只有矿区附近的水源被污染？上游只有……\"他停住了。\n\n上游只有格雷格的药材种植园。",
      "imageUrl": "", "imagePrompt": "An old doctor presenting medical documents by lamplight, serious expression",
      "isRoot": false, "positionX": 500, "positionY": 340, "metadata": null
    },
    {
      "id": -10, "storyId": 0, "nodeKey": "villager_gossip",
      "narrative": "你决定先走访镇民收集信息。矿工代表的妻子，一个叫玛莎的中年妇女，给了你关键线索。\n\n\"上尉，我男人让我别乱说。但人都快死光了——\"她四下看了看，\"两个月前，有陌生人来矿区。穿得体面，不像矿主的人。他们和矿主关在屋里谈了一整夜。\"\n\n\"第二天矿主就下令扩大开采。我们问挖什么，他说'灰色的那种'。\"\n\n另一个矿工的妻子插嘴：\"我男人说，那种石头以前都是扔掉的。突然就值钱了？谁信。\"\n\n玛莎抓住你的手臂：\"上尉，矿主死前烧了一封信。但没烧干净——我男人从灰里捡到了这个。\"\n\n她递给你半张残页，上面只看得清一个印章——鹰盾王国贵族议会的纹章。",
      "imageUrl": "", "imagePrompt": "Village women whispering secrets in a dim room, one handing over a burned letter fragment",
      "isRoot": false, "positionX": 500, "positionY": 400, "metadata": null
    },
    {
      "id": -11, "storyId": 0, "nodeKey": "mountain_truth",
      "narrative": "艾拉在枯死的月根旁边挖了很久，最终确认了她的怀疑。\n\n\"土壤里有灰泪矿渣，\"她说，\"有人把矿渣倾倒在山泉上游。雨水把它冲下来，污染了整条水系——包括镇上的水源和月根的生长地。\"\n\n她站起来，手上沾满灰色泥土：\"这不是瘟疫，上尉。这是投毒。而且投毒的人知道月根能解毒——所以他们连解药一起毁掉了。\"\n\n远处传来雷声。初冬的暴风雨要来了。\n\n艾拉看着你：\"你打算告诉镇民真相吗？如果他们知道这不是天灾，而是人祸——你觉得会发生什么？\"",
      "imageUrl": "", "imagePrompt": "A woman kneeling by contaminated soil on a mountain, gray residue visible, storm clouds gathering",
      "isRoot": false, "positionX": 700, "positionY": 50, "metadata": null
    },
    {
      "id": -12, "storyId": 0, "nodeKey": "merchant_deal",
      "narrative": "格雷格最终交出了月根——但附带了条件。\n\n\"上尉，我不白给。\"他把一份契约推到你面前，\"我要求灰鹰骑士团签署独家采购协议。以后石桥镇所有军用药材，必须从我这里买。十年。\"\n\n你知道这意味着什么：格雷格会垄断整个边境的药材供应。在瘟疫结束之后，他会用这个地位抬高所有药价。但此刻——\n\n格雷格看出了你的犹豫：\"或者你可以看着他们死。你的选择。\"\n\n他凑近了一点，声音忽然变得奇怪：\"顺便说一句，我知道你在查什么。我劝你别查太深。有些事……知道的人活不长。\"",
      "imageUrl": "", "imagePrompt": "A cunning merchant sliding a contract across a table, smug smile, shelves of herbs behind him",
      "isRoot": false, "positionX": 700, "positionY": 120, "metadata": null
    },
    {
      "id": -13, "storyId": 0, "nodeKey": "quarantine_cost",
      "narrative": "封锁持续了五天。粮食耗尽的第三天，有人开始拆木栅栏当柴烧。第七天，你接到了第一份死亡报告——不是瘟疫，是冻死的。\n\n一个老人，六十七岁，把仅剩的食物给了孙子。\n\n多里安把报告递给你时手在发抖：\"长官，封锁区里已经有十四人死亡。其中九个不是瘟疫——是饥寒。\"\n\n他看着你，眼眶发红：\"我们在杀他们。比瘟疫杀得还快。\"\n\n窗外，你能看到封锁区的炊烟越来越少。那些烟，代表着一户户家庭正在熄灭。",
      "imageUrl": "", "imagePrompt": "A bleak quarantine zone in winter, fewer and fewer smoke columns rising, snow-covered barricades",
      "isRoot": false, "positionX": 700, "positionY": 200, "metadata": null
    },
    {
      "id": -14, "storyId": 0, "nodeKey": "plague_secret",
      "narrative": "你在疫区待了两天。矿工代表带着你走遍了矿井和水路。\n\n真相在你面前铺开：灰泪矿渣被倾倒在山泉上游，污染了整个水系。矿主是执行者，但他上面还有人。那封烧掉的信、贵族议会的纹章、格雷格突然丰富的药材储备——所有线索都指向同一个方向。\n\n但你没有直接证据。矿主死了，信烧了，格雷格绝不会作证。\n\n矿工代表在你离开时说了一句话：\"上尉，你查到的这些，值几条命？我的命？你的命？还是整个镇子的命？\"\n\n他不是在威胁你。他在提醒你——有些真相，比瘟疫更危险。",
      "imageUrl": "", "imagePrompt": "Deep inside a mine shaft, gray mineral deposits on walls, a miner showing evidence to a knight",
      "isRoot": false, "positionX": 700, "positionY": 280, "metadata": null
    },
    {
      "id": -15, "storyId": 0, "nodeKey": "forensic_findings",
      "narrative": "马库斯医生的最终报告证实了最坏的猜测。\n\n\"灰泪矿渣中的毒素是人工合成的，\"他指着显微镜下的样本，\"自然界不存在这种分子结构。有人把矿石加工后投放到水源里——这不是意外泄露，是蓄意投毒。\"\n\n老医生放下报告，疲惫地靠在椅背上：\"上尉，我活了六十五年，经历过两场战争。但这件事……比任何战争都可怕。因为战争至少知道自己在和谁打。\"\n\n他看着你：\"你打算怎么做？告诉镇民，让他们暴动？报告上级，等他几个月后才回复？还是——当作不知道？\"",
      "imageUrl": "", "imagePrompt": "A microscope on a desk with gray mineral samples, old doctor looking exhausted",
      "isRoot": false, "positionX": 700, "positionY": 340, "metadata": null
    },
    {
      "id": -16, "storyId": 0, "nodeKey": "rumor_storm",
      "narrative": "你走访村民的事没能保密。消息像野火一样在镇上传开。\n\n最初是\"骑士在调查什么\"，然后变成\"矿主被人害死\"，最后成了\"贵族在水源里投毒要灭掉石桥镇\"。\n\n镇民开始聚集在广场上，群情激愤。有人喊着要去烧格雷格的药铺，有人要冲进军营抢武器。多里安紧急调了六名士兵守住军火库。\n\n矿工代表找到你：\"上尉，我妻子说漏嘴了。现在怎么办？如果你不给他们一个交代，他们自己会去找。\"\n\n远处传来玻璃碎裂的声音——有人砸了格雷格的窗户。",
      "imageUrl": "", "imagePrompt": "An angry mob gathering in a town square, torches, soldiers trying to maintain order",
      "isRoot": false, "positionX": 700, "positionY": 400, "metadata": null
    },
    {
      "id": -17, "storyId": 0, "nodeKey": "final_choice_a",
      "narrative": "你召集了所有人——艾拉、多里安、马库斯、矿工代表——在军帐里摊开了所有证据。\n\n灰泪矿渣。被污染的水源。贵族议会的纹章。格雷格的可疑行为。\n\n\"这就是我们面对的，\"你说，\"一场被制造出来的瘟疫。\"\n\n多里安握紧了剑柄：\"长官，下令吧。我们可以——\"\n\n\"可以什么？\"艾拉打断他，\"冲进格雷格的药铺逼他招供？等他招了，人已经死了三十个了。\"\n\n马库斯缓缓说：\"或者……我们先救人。真相以后再说。\"\n\n矿工代表一直沉默，此刻抬起头：\"我的兄弟们死在矿井里。如果你们只救人不追凶，那些人的命算什么？\"",
      "imageUrl": "", "imagePrompt": "A war council in a tent, documents spread on a table, people with conflicting emotions",
      "isRoot": false, "positionX": 800, "positionY": 130, "metadata": null
    },
    {
      "id": -18, "storyId": 0, "nodeKey": "final_choice_b",
      "narrative": "封锁区的状况已经到了极限。你必须现在做出决定。\n\n多里安建议：\"长官，解封吧。让艾拉带着月根进去治疗。我们的人负责维持秩序。\"\n\n但你看到了封锁区传来的另一份报告：有人在后山发现了一条走私通道。封锁区里至少有二十人已经通过那条通道离开了——他们可能带着瘟疫去了别的村镇。\n\n\"如果我们现在解封，\"你说，\"这些人扩散出去的瘟疫你怎么追？\"\n\n多里安沉默了。他知道你说得对。\n\n\"那……继续封锁？\"\n\n你看着窗外的封锁区。炊烟比昨天又少了三道。",
      "imageUrl": "", "imagePrompt": "A commander staring out a window at a quarantined zone, fewer smoke columns each day",
      "isRoot": false, "positionX": 800, "positionY": 250, "metadata": null
    },
    {
      "id": -19, "storyId": 0, "nodeKey": "final_choice_c",
      "narrative": "广场上的暴民越来越多。你走出军帐，站在他们面前。\n\n数百双眼睛盯着你——恐惧、愤怒、绝望。\n\n\"我知道你们想知道什么，\"你的声音在广场上回荡，\"是的，这不是天灾。水源被人污染了。\"\n\n人群炸开了锅。你提高了声音：\"但此刻追究凶手不是最重要的——救人是。我已经拿到了治疗用的月根。接下来的十二小时，我会组织——\"\n\n一个声音从人群中喊出来：\"谁干的？！告诉我们谁干的！\"\n\n你看到了格雷格——他就站在人群边缘，脸色苍白，一动不动地看着你。\n\n他看到了你看他的眼神。你知道他也明白——这一刻，你手中握着的不仅是真相，还有一颗随时会引爆的炸弹。",
      "imageUrl": "", "imagePrompt": "A knight standing before an angry crowd in a town square, facing hundreds of desperate faces",
      "isRoot": false, "positionX": 800, "positionY": 370, "metadata": null
    },
    {
      "id": -20, "storyId": 0, "nodeKey": "ending_glory",
      "narrative": "你选择了救人。艾拉带着月根冲进了疫区，你安排多里安带一队人护送她。\n\n治疗在混乱中展开。月根有效——高热退了，咳嗽减轻了。到第七天，最后一批病人脱离了危险。\n\n但多里安没有回来。\n\n他在护送艾拉的第三天，为了堵住一条被暴民冲破的封锁线，一个人挡在路口。等援兵赶到时，他已经倒在血泊中——不是瘟疫，是一把来自人群中的匕首。\n\n你在他留下的遗物中找到了一封信：\"长官，如果我出了什么事，请不要自责。灰鹰骑士团的誓言——以命护民。我做到了。\"\n\n石桥镇活了下来。你得到了晋升和勋章。但在每一个失眠的夜晚，你都能看到多里安站在路口的身影。\n\n他二十三岁。",
      "imageUrl": "", "imagePrompt": "A medal ceremony in a gray town, a lone knight accepting with a hollow expression, an empty spot beside him",
      "isRoot": false, "positionX": 900, "positionY": 50, "metadata": {"ending_type": "good"}
    },
    {
      "id": -21, "storyId": 0, "nodeKey": "ending_lament",
      "narrative": "你拒绝牺牲任何人。你坚持等到上级的正式命令和增援到来。\n\n增援在第十八天到达。那时石桥镇已经死了二十七人。但你还活着，所有人都还活着——\n\n不对。第三十二天，王国卫生部的急报送到了：省城出现了同样症状的病例。\n\n你追踪了路线——那些通过后山走私通道离开的人，把灰泪毒素带到了三个村镇。两个月内，整个行省有超过两千人感染。\n\n最终死亡人数：四百六十三人。\n\n是石桥镇全部人口的两倍。\n\n艾拉不再和你说话。马库斯医生申请调离。多里安仍然忠诚，但他看你的眼神里多了一层东西——不是责备，是困惑。他不明白，一个好人的选择，怎么会杀死这么多人。\n\n你也不明白。",
      "imageUrl": "", "imagePrompt": "A map showing plague spreading across an entire province, red dots multiplying",
      "isRoot": false, "positionX": 900, "positionY": 130, "metadata": {"ending_type": "neutral"}
    },
    {
      "id": -22, "storyId": 0, "nodeKey": "ending_iron",
      "narrative": "你下令扩大封锁范围，把整个石桥镇围了起来。军队接管了食物和药品的分配，任何试图离开的人——\n\n你不去想那些人的结局。\n\n瘟疫在第三周被控制住了。月根确实有效，但你只给\"安全区\"的人发放——那些没有接触过感染者的人。至于已经感染的……\n\n马库斯最后一次来找你时，眼睛是红的：\"上尉，隔离区里有六个孩子。他们只是发烧——\"\n\n\"规则就是规则。\"\n\n你不知道这句话是怎么说出口的。也许是战争教会了你，也许是格雷格的话——\"你的选择\"——一直在你耳边回响。\n\n最终死亡人数：九十七人。其中四十三人死于瘟疫，五十四人死于封锁引发的饥寒和暴力。\n\n你保住了大多数人的命。但石桥镇的每个人——包括那些被你救下的人——看你的目光都变了。\n\n你不再是雷恩上尉。你是那个用铁腕终结瘟疫的人。这个称号将跟随你到退役、到老年、到墓碑上。",
      "imageUrl": "", "imagePrompt": "A fortified quarantine zone from above, military order, gray and bleak, smoke from burning",
      "isRoot": false, "positionX": 900, "positionY": 210, "metadata": {"ending_type": "neutral"}
    },
    {
      "id": -23, "storyId": 0, "nodeKey": "ending_fall",
      "narrative": "你亲自走进了疫区。不是作为指挥官，而是作为一个和所有人一起承受后果的人。\n\n你帮艾拉分发药物，帮马库斯处理尸体，帮矿工们修复被封锁破坏的家园。你告诉多里安——如果三天后你没有消息，由他接管一切。\n\n第三天晚上，你开始咳嗽。\n\n第五天，你咳出了灰色的血。\n\n在高烧中，你看到了多里安冲进疫区。他骂你愚蠢，骂你逞英雄，然后把你扛了起来。你感觉到他在奔跑，感觉到冷空气灌进你的肺——已经不是空气了，是灰。\n\n你最后的清醒时刻，看到的是多里安的脸。他的眼眶红了，但没有哭。\n\n\"我会完成你的使命，长官。\"\n\n你知道他会的。这让你在最后的黑暗中，感到了一丝安慰。",
      "imageUrl": "", "imagePrompt": "A sick knight lying in a cot, a young soldier holding his hand, gray light through a window",
      "isRoot": false, "positionX": 900, "positionY": 290, "metadata": {"ending_type": "bad"}
    },
    {
      "id": -24, "storyId": 0, "nodeKey": "ending_truth",
      "narrative": "你带着半封信、矿工的证词、马库斯的尸检报告和艾拉的土壤样本——骑马赶往省城。\n\n六天后，你站在了省城卫戍司令的面前。他看完你的报告后，沉默了很长时间。\n\n\"雷恩上尉，你知道这份报告意味着什么吗？\"他把贵族议会的纹章残页放在桌上，\"这意味着——王国最显赫的三个家族，可能与一场屠杀有关。\"\n\n\"我知道。\"\n\n\"你有直接证据吗？\"\n\n\"没有。矿主死了，信烧了。但逻辑链是完整的。\"\n\n司令站起来，走到窗前。良久，他说：\"我会安排秘密调查。在调查结束之前——你不能回石桥镇，不能联系任何人。你和你的家人，需要被保护起来。\"\n\n他转过身：\"这不是奖励，上尉。这是代价。真相大白的那天，你可能已经不是英雄了——你是风暴中心的那个人。\"\n\n你接受了。石桥镇的瘟疫在第十五天被赶到的增援部队控制住了。你没能亲眼看到。\n\n但你知道，总有一天，真相会浮出水面。无论代价是什么。",
      "imageUrl": "", "imagePrompt": "A knight presenting evidence to a military commander in a grand office, serious atmosphere",
      "isRoot": false, "positionX": 900, "positionY": 360, "metadata": {"ending_type": "neutral"}
    },
    {
      "id": -25, "storyId": 0, "nodeKey": "ending_dawn",
      "narrative": "你站在广场上，面对所有人，说出了你最终的决定。\n\n\"格雷格的药铺将被军队接管。所有月根免费发放给每一个需要的人。从现在起，所有人按照军令行动——不是因为我是对的，而是因为犹豫会杀死更多人。\"\n\n你转头看向格雷格：\"至于真相……瘟疫结束后，我会追究每一个责任人。但现在——救人优先。\"\n\n格雷格松了一口气。矿工代表咬紧了牙关。多里安什么都没说，只是握紧了剑柄。\n\n治疗开始了。秩序建立起来了。到第七天，最后一批病人脱离危险。\n\n你做到了。大多数人活了下来。\n\n但矿工代表再也没有和你说过话。他的兄弟们死在矿井里，而你选择了\"以后再说\"。格雷格在你追查之前就消失了——有人说他带着药材和金币去了邻国。\n\n第十五天的黎明，你独自骑马离开了石桥镇。身后是活下来的镇民，前方是漫长的道路。\n\n你不是英雄。你也不是恶人。你只是——做出了选择的人。\n\n就像所有人一样。",
      "imageUrl": "", "imagePrompt": "A lone rider leaving a gray stone town at dawn, long shadow on the road, neither triumphant nor defeated",
      "isRoot": false, "positionX": 900, "positionY": 430, "metadata": {"ending_type": "neutral"}
    }
  ],
  "choices": [
    {"id": 0, "storyId": 0, "fromNodeId": -1, "toNodeId": -2, "choiceText": "去找药师艾拉——也许民间有办法", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -1, "toNodeId": -3, "choiceText": "回军营——必须依靠骑士团的力量", "sortOrder": 1},
    {"id": 0, "storyId": 0, "fromNodeId": -1, "toNodeId": -4, "choiceText": "先查清瘟疫的来源——盲目行动只会更糟", "sortOrder": 2},

    {"id": 0, "storyId": 0, "fromNodeId": -2, "toNodeId": -5, "choiceText": "带人上灰岭采药——危险但能拿到新鲜月根", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -2, "toNodeId": -6, "choiceText": "直接去找格雷格——强制征用他的库存", "sortOrder": 1},

    {"id": 0, "storyId": 0, "fromNodeId": -3, "toNodeId": -7, "choiceText": "率队封锁疫区——先控制住扩散", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -3, "toNodeId": -8, "choiceText": "我亲自去疫区——必须亲眼看到情况", "sortOrder": 1},

    {"id": 0, "storyId": 0, "fromNodeId": -4, "toNodeId": -9, "choiceText": "让马库斯继续尸检——需要更多科学证据", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -4, "toNodeId": -10, "choiceText": "去走访矿工家属——民间往往知道得更多", "sortOrder": 1},

    {"id": 0, "storyId": 0, "fromNodeId": -5, "toNodeId": -11, "choiceText": "继续调查土壤污染的原因", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -6, "toNodeId": -12, "choiceText": "听听格雷格的条件", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -7, "toNodeId": -13, "choiceText": "继续封锁，等待后续", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -8, "toNodeId": -14, "choiceText": "深入矿井调查真相", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -9, "toNodeId": -15, "choiceText": "等待最终报告", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -10, "toNodeId": -16, "choiceText": "处理失控的谣言", "sortOrder": 0},

    {"id": 0, "storyId": 0, "fromNodeId": -11, "toNodeId": -17, "choiceText": "回到军帐做出最终决定", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -12, "toNodeId": -17, "choiceText": "带着月根和疑问，召集所有人", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -13, "toNodeId": -18, "choiceText": "面对封锁区的残酷现实", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -14, "toNodeId": -18, "choiceText": "回到镇上，面对必须做的决定", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -15, "toNodeId": -19, "choiceText": "面对广场上的镇民", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -16, "toNodeId": -19, "choiceText": "站出来给所有人一个交代", "sortOrder": 0},

    {"id": 0, "storyId": 0, "fromNodeId": -17, "toNodeId": -20, "choiceText": "先救人。真相可以等。让艾拉带月根进疫区。", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -17, "toNodeId": -21, "choiceText": "等一等。在没有完整计划之前不要冲动。", "sortOrder": 1},

    {"id": 0, "storyId": 0, "fromNodeId": -18, "toNodeId": -22, "choiceText": "继续封锁。宁可错杀不可放过。", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -18, "toNodeId": -23, "choiceText": "我自己进去。和他们一起承担。", "sortOrder": 1},

    {"id": 0, "storyId": 0, "fromNodeId": -19, "toNodeId": -24, "choiceText": "把证据带到省城。让更大的力量来处理。", "sortOrder": 0},
    {"id": 0, "storyId": 0, "fromNodeId": -19, "toNodeId": -25, "choiceText": "现在不是追究的时候。先救人，后算账。", "sortOrder": 1}
  ]
}
JSONEOF
)

GRAPH=$(echo "$GRAPH" | jq --argjson sid "$STORY_ID" '.nodes |= map(.storyId = $sid) | .choices |= map(.storyId = $sid)')

GRAPH_RESP=$(api PUT "/stories/$STORY_ID/nodes" "${AUTH[@]}" -d "$GRAPH")
GRAPH_MSG=$(echo "$GRAPH_RESP" | jq -r '.data.message // .message // "unknown"')
log "${GREEN}  Graph saved: $GRAPH_MSG${NC}"

# Publish
api PUT "/stories/$STORY_ID" "${AUTH[@]}" -d '{"status":"published"}' > /dev/null
log "${GREEN}  Published!${NC}"

# ============================================================
# 4. Verify
# ============================================================
log "${YELLOW}[4/4] Verifying story...${NC}"

# Check node count
NODES=$(api GET "/stories/$STORY_ID/nodes" "${AUTH[@]}")
NODE_COUNT=$(echo "$NODES" | jq '.data | length')
CHOICES_COUNT=$(echo "$GRAPH" | jq '.choices | length')
log "  Nodes: $NODE_COUNT"
log "  Choices: $CHOICES_COUNT"

# Quick play test — path to 鹰之荣耀
log "\n  ${CYAN}Test path: 鹰之荣耀${NC}"
PLAY=$(api POST "/play/start/$STORY_ID")
SESSION_ID=$(echo "$PLAY" | jq -r '.data.session.id')
NODE_KEY=$(echo "$PLAY" | jq -r '.data.currentNode.nodeKey')
log "    Start → $NODE_KEY"

# Choose "去找药师艾拉"
C1=$(echo "$PLAY" | jq -r '.data.choices[] | select(.choiceText | startswith("去找药师")) | .id')
P2=$(api POST "/play/session/$SESSION_ID/choice" -d "{\"choiceId\": $C1}")
NODE_KEY=$(echo "$P2" | jq -r '.data.currentNode.nodeKey')
log "    → $NODE_KEY"

# Choose "带人上灰岭采药"
C2=$(echo "$P2" | jq -r '.data.choices[] | select(.choiceText | startswith("带人上")) | .id')
P3=$(api POST "/play/session/$SESSION_ID/choice" -d "{\"choiceId\": $C2}")
NODE_KEY=$(echo "$P3" | jq -r '.data.currentNode.nodeKey')
log "    → $NODE_KEY"

# Continue → 山岭真相
C3=$(echo "$P3" | jq -r '.data.choices[0].id')
P4=$(api POST "/play/session/$SESSION_ID/choice" -d "{\"choiceId\": $C3}")
NODE_KEY=$(echo "$P4" | jq -r '.data.currentNode.nodeKey')
log "    → $NODE_KEY"

# Continue → 最终抉择A
C4=$(echo "$P4" | jq -r '.data.choices[0].id')
P5=$(api POST "/play/session/$SESSION_ID/choice" -d "{\"choiceId\": $C4}")
NODE_KEY=$(echo "$P5" | jq -r '.data.currentNode.nodeKey')
log "    → $NODE_KEY"

# Choose → 鹰之荣耀
C5=$(echo "$P5" | jq -r '.data.choices[] | select(.choiceText | startswith("先救人")) | .id')
P6=$(api POST "/play/session/$SESSION_ID/choice" -d "{\"choiceId\": $C5}")
ENDING=$(echo "$P6" | jq -r '.data.endingType')
COMPLETE=$(echo "$P6" | jq -r '.data.isComplete')
log "    → ending: $ENDING (complete: $COMPLETE)"

# Summary
log "\n${CYAN}========================================${NC}"
log "${CYAN}  灰鹰之歌${NC}"
log "${CYAN}========================================${NC}"
log "Story ID: $STORY_ID"
log "Nodes: $NODE_COUNT"
log "Choices: $CHOICES_COUNT"
log "Paths: 3条主线 → 3个关键抉择 → 6个结局"
log ""
log "结局（非好坏二分）:"
log "  鹰之荣耀 — 你救了大多数人，但失去了多里安"
log "  鹰之哀歌 — 你保全了所有人，瘟疫却扩散了"
log "  铁腕秩序 — 你用铁血手段终结一切，代价是人性"
log "  灰鹰陨落 — 你选择与镇民共存亡"
log "  真相大白 — 你发现了令人不安的真相"
log "  血色黎明 — 最务实的选择，活下来但不再英雄"
log ""
log "${GREEN}Done!${NC}"
