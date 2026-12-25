package art

import (
	"image"
	"image/color"
	"math"
	"strings"
)

// A scene is one little performance: a face, a way of moving and some props.
type scene struct {
	eyes  string // "", closed, joy, teary, cry, dizzy, wide, angry, left, right
	mouth string // "", open, o, tongue, chew, pout, flat, grin
	move  string // "", hop, sway, shake, flip, roll, puff, nod
	props []prop
}

type prop struct {
	sprite string
	x, y   int
	path   string // "", bob, rise, fall, fly, toss, orbit, bite
}

func at(sprite string, x, y int, path string) prop { return prop{sprite, x, y, path} }

var scenes = map[string]scene{
	// food
	"cookie":   {mouth: "chew", props: []prop{at("cookie", 24, 24, "bite")}},
	"berry":    {eyes: "joy", mouth: "chew", props: []prop{at("berry", 24, 23, "bite")}},
	"riceball": {mouth: "chew", props: []prop{at("riceball", 23, 23, "bite")}},
	"bottle":   {eyes: "closed", mouth: "o", props: []prop{at("bottle", 20, 19, "bob")}},
	"puree":    {mouth: "chew", props: []prop{at("bowl", 23, 25, ""), at("spoon", 22, 18, "bob")}},
	"icecream": {eyes: "joy", mouth: "tongue", props: []prop{at("icecream", 24, 19, "bob")}},
	"noodles":  {eyes: "closed", mouth: "chew", props: []prop{at("bowl", 12, 25, ""), at("steam", 13, 19, "rise")}},
	"tea":      {eyes: "closed", props: []prop{at("cup", 23, 22, "bob"), at("steam", 24, 16, "rise")}},
	"soup":     {mouth: "o", props: []prop{at("bowl", 23, 25, ""), at("steam", 24, 19, "rise")}},
	"burp":     {eyes: "wide", mouth: "o", move: "puff", props: []prop{at("cloud", 22, 16, "rise")}},
	"yum":      {eyes: "joy", mouth: "tongue", move: "sway", props: []prop{at("heart", 25, 6, "rise")}},
	"candy":    {eyes: "joy", mouth: "tongue", move: "hop", props: []prop{at("candy", 24, 20, "bob")}},
	// play
	"ball":       {mouth: "grin", move: "hop", props: []prop{at("ball", 25, 24, "toss")}},
	"balloon":    {mouth: "grin", move: "sway", props: []prop{at("balloon", 24, 3, "bob")}},
	"butterfly":  {eyes: "wide", move: "hop", props: []prop{at("butterfly", 0, 7, "fly")}},
	"kite":       {eyes: "joy", props: []prop{at("kite", 22, 1, "bob")}},
	"rattle":     {eyes: "joy", mouth: "open", move: "shake", props: []prop{at("rattle", 24, 19, "bob"), at("note", 3, 10, "rise")}},
	"bubbles":    {eyes: "wide", mouth: "o", props: []prop{at("bubble", 22, 18, "rise"), at("bubble", 2, 24, "rise"), at("bubble", 26, 28, "rise")}},
	"peekaboo":   {eyes: "joy", mouth: "open", props: []prop{at("hands", 8, 17, "toss")}},
	"blocks":     {mouth: "tongue", move: "nod", props: []prop{at("block", 1, 25, ""), at("block", 26, 25, ""), at("block", 26, 20, "bob")}},
	"crayon":     {mouth: "tongue", move: "sway", props: []prop{at("paper", 22, 25, ""), at("crayon", 24, 20, "bob")}},
	"skate":      {mouth: "grin", move: "sway", props: []prop{at("skate", 10, 29, "")}},
	"music":      {eyes: "closed", mouth: "grin", move: "sway", props: []prop{at("phones", 7, 10, ""), at("note", 1, 12, "rise"), at("note", 27, 18, "rise")}},
	"gamepad":    {eyes: "wide", mouth: "tongue", move: "shake", props: []prop{at("gamepad", 12, 25, "")}},
	"juggle":     {eyes: "wide", props: []prop{at("ball", 3, 14, "orbit")}},
	"sing":       {eyes: "closed", mouth: "open", move: "sway", props: []prop{at("note", 2, 14, "rise"), at("note", 26, 9, "rise"), at("note", 24, 24, "rise")}},
	"dance":      {eyes: "joy", mouth: "grin", move: "flip", props: []prop{at("note", 2, 8, "bob"), at("note", 26, 6, "bob")}},
	"somersault": {eyes: "joy", mouth: "open", move: "roll"},
	"yoga":       {eyes: "closed", move: "nod", props: []prop{at("spark", 2, 8, "bob"), at("spark", 26, 12, "bob")}},
	"read":       {eyes: "right", props: []prop{at("book", 11, 25, "")}},
	"coffee":     {eyes: "closed", mouth: "grin", props: []prop{at("cup", 23, 22, "bob"), at("steam", 24, 16, "rise")}},
	"water":      {eyes: "right", mouth: "grin", props: []prop{at("flower", 25, 23, ""), at("can", 22, 12, "bob"), at("drop", 26, 18, "fall")}},
	"knit":       {eyes: "closed", props: []prop{at("yarn", 24, 25, "bob"), at("needles", 11, 23, "bob")}},
	"newspaper":  {eyes: "right", mouth: "flat", props: []prop{at("paper", 11, 23, ""), at("paper", 16, 23, "")}},
	"birdfeed":   {eyes: "right", mouth: "grin", props: []prop{at("bird", 25, 25, "bob"), at("drop", 22, 24, "fall")}},
	"nodoff":     {eyes: "closed", mouth: "o", move: "nod", props: []prop{at("zed", 25, 5, "rise")}},
	"radio":      {eyes: "joy", move: "sway", props: []prop{at("radio", 23, 23, ""), at("note", 25, 15, "rise")}},
	// small idle things
	"hiccup":    {eyes: "wide", mouth: "o", move: "hop", props: []prop{at("bang", 26, 8, "")}},
	"sneeze":    {eyes: "closed", mouth: "open", move: "shake", props: []prop{at("cloud", 21, 18, "rise")}},
	"suckthumb": {eyes: "closed", props: []prop{at("pacifier", 14, 22, "")}},
	"wobble":    {move: "shake"},
	"hatchpeek": {move: "sway", props: []prop{at("crack", 11, 8, "")}},
	"eggdream":  {move: "nod", props: []prop{at("heart", 25, 8, "rise")}},
	"eggbounce": {move: "hop"},
	// washing
	"bath":     {eyes: "joy", mouth: "grin", props: []prop{at("tub", 4, 22, ""), at("duck", 22, 17, "bob"), at("bubble", 3, 20, "rise"), at("bubble", 14, 18, "rise")}},
	"shower":   {eyes: "closed", mouth: "grin", move: "sway", props: []prop{at("showerhead", 11, 0, ""), at("drop", 8, 6, "fall"), at("drop", 15, 9, "fall"), at("drop", 23, 7, "fall")}},
	"scrub":    {eyes: "closed", mouth: "o", move: "shake", props: []prop{at("brush", 22, 14, "bob"), at("bubble", 4, 14, "rise"), at("bubble", 24, 24, "rise")}},
	"powder":   {eyes: "closed", mouth: "o", props: []prop{at("cloud", 2, 20, "rise"), at("cloud", 24, 16, "rise"), at("spark", 25, 4, "bob")}},
	"shakedry": {eyes: "closed", mouth: "grin", move: "shake", props: []prop{at("drop", 2, 12, "fall"), at("drop", 27, 16, "fall"), at("spark", 25, 3, "bob"), at("spark", 3, 4, "bob")}},
	// medicine
	"spoonful": {eyes: "closed", mouth: "tongue", move: "shake", props: []prop{at("spoon", 22, 20, "bob")}},
	"pill":     {eyes: "wide", mouth: "o", props: []prop{at("pill", 23, 21, "bite"), at("drop", 25, 12, "fall")}},
	"thermo":   {eyes: "teary", mouth: "flat", props: []prop{at("thermo", 18, 21, "")}},
	// sleep and waking
	"blanket":  {eyes: "closed", props: []prop{at("blanket", 6, 24, ""), at("zed", 25, 5, "rise")}},
	"snot":     {eyes: "closed", mouth: "o", move: "nod", props: []prop{at("bubble", 18, 20, "bob"), at("zed", 25, 5, "rise")}},
	"teddy":    {eyes: "closed", mouth: "grin", props: []prop{at("teddy", 1, 22, ""), at("zed", 25, 5, "rise")}},
	"nightcap": {eyes: "closed", move: "nod", props: []prop{at("nightcap", 12, 4, ""), at("zed", 25, 5, "rise")}},
	"stretch":  {eyes: "closed", mouth: "open", move: "puff", props: []prop{at("spark", 26, 8, "bob")}},
	"sunrise":  {eyes: "joy", mouth: "open", move: "hop", props: []prop{at("sun", 1, 1, "bob")}},
	// being petted
	"giggle":     {eyes: "joy", mouth: "open", move: "shake", props: []prop{at("heart", 25, 8, "rise")}},
	"nuzzle":     {eyes: "joy", mouth: "grin", move: "sway", props: []prop{at("heart", 2, 10, "rise"), at("heart", 25, 4, "rise")}},
	"spin":       {eyes: "joy", mouth: "grin", move: "flip"},
	"heartburst": {eyes: "joy", mouth: "open", move: "hop", props: []prop{at("heart", 1, 2, "rise"), at("heart", 8, 8, "rise"), at("heart", 19, 4, "rise"), at("heart", 26, 10, "rise"), at("heart", 2, 20, "rise"), at("heart", 25, 24, "rise")}},
	"pout":       {eyes: "angry", mouth: "pout", move: "puff", props: []prop{at("anger", 24, 5, "bob")}},
	"hmph":       {eyes: "closed", mouth: "pout", move: "flip", props: []prop{at("cloud", 23, 18, "rise")}},
	// feelings
	"teary":     {eyes: "teary", mouth: "flat"},
	"raincloud": {eyes: "teary", mouth: "flat", props: []prop{at("raincloud", 11, 0, "bob"), at("drop", 11, 6, "fall"), at("drop", 19, 7, "fall")}},
	"sigh":      {eyes: "closed", mouth: "flat", move: "nod", props: []prop{at("cloud", 22, 20, "rise")}},
	"sob":       {eyes: "cry", mouth: "open", move: "shake"},
	"wail":      {eyes: "cry", mouth: "open", move: "hop", props: []prop{at("drop", 3, 14, "fall"), at("drop", 27, 12, "fall")}},
	"dizzy":     {eyes: "dizzy", mouth: "o", move: "sway", props: []prop{at("spark", 6, 5, "orbit")}},
	"nope":      {eyes: "closed", mouth: "flat", move: "shake"},
	"turnaway":  {eyes: "left", mouth: "pout", props: []prop{at("bang", 26, 8, "")}},
	// wins
	"trophy":   {eyes: "joy", mouth: "open", move: "hop", props: []prop{at("trophy", 24, 20, "bob")}},
	"confetti": {eyes: "joy", mouth: "open", move: "flip", props: []prop{at("spark", 2, 2, "fall"), at("heart", 12, 0, "fall"), at("spark", 26, 6, "fall"), at("note", 20, 3, "fall")}},
	"cake":     {eyes: "joy", mouth: "tongue", move: "sway", props: []prop{at("cake", 22, 21, ""), at("spark", 2, 5, "bob")}},
	// surprises and special days
	"gift":      {eyes: "wide", mouth: "open", move: "hop", props: []prop{at("gift", 23, 23, ""), at("spark", 24, 14, "rise"), at("heart", 3, 12, "rise")}},
	"rainbow":   {eyes: "joy", mouth: "grin", props: []prop{at("rainbow", 7, 0, ""), at("spark", 1, 10, "bob")}},
	"snow":      {eyes: "joy", mouth: "o", move: "sway", props: []prop{at("flake", 2, 2, "fall"), at("flake", 9, 0, "fall"), at("flake", 22, 4, "fall"), at("flake", 28, 1, "fall"), at("snowman", 25, 22, "")}},
	"fireworks": {eyes: "wide", mouth: "open", move: "hop", props: []prop{at("burst", 1, 1, "bob"), at("burst", 24, 4, "rise"), at("spark", 13, 1, "rise")}},
	"picnic":    {eyes: "joy", mouth: "chew", props: []prop{at("basket", 22, 22, ""), at("riceball", 1, 24, "bite"), at("butterfly", 0, 6, "fly")}},
	"mouse":     {eyes: "right", mouth: "grin", props: []prop{at("mouse", 24, 26, "bob"), at("heart", 26, 17, "rise")}},
	"duckling":  {eyes: "joy", mouth: "open", move: "sway", props: []prop{at("duck", 0, 24, "bob"), at("duck", 25, 24, "bob")}},
	"fish":      {eyes: "wide", mouth: "o", props: []prop{at("fish", 0, 6, "fly"), at("bubble", 3, 20, "rise"), at("bubble", 26, 18, "rise")}},
	"ufo":       {eyes: "wide", mouth: "o", move: "hop", props: []prop{at("ufo", 0, 1, "fly")}},
	"bloom":     {eyes: "joy", mouth: "grin", move: "sway", props: []prop{at("flower", 1, 23, "bob"), at("flower", 27, 23, "bob"), at("heart", 13, 0, "rise")}},
	"umbrella":  {mouth: "grin", move: "sway", props: []prop{at("umbrella", 10, 0, ""), at("drop", 2, 4, "fall"), at("drop", 26, 8, "fall")}},
	"magic":     {eyes: "closed", mouth: "grin", props: []prop{at("spark", 4, 12, "orbit"), at("wand", 24, 19, "bob")}},
	"treasure":  {eyes: "wide", mouth: "open", move: "hop", props: []prop{at("coin", 24, 25, "toss"), at("spark", 2, 14, "bob")}},
	"firefly":   {eyes: "wide", props: []prop{at("coin", 2, 8, "orbit"), at("spark", 26, 20, "rise")}},
	"wish":      {eyes: "closed", mouth: "grin", move: "nod", props: []prop{at("star", 0, 1, "fly"), at("heart", 25, 14, "rise"), at("spark", 2, 14, "bob")}},
}

// acts lists the scenes for each activity by life stage; "" is for any stage without its own.
var acts = map[string]map[string]string{
	"feed": {"": "cookie berry riceball yum", "baby": "bottle puree yum burp", "child": "cookie candy icecream berry",
		"teen": "noodles icecream riceball burp", "adult": "riceball noodles berry coffee", "elder": "tea soup riceball cookie"},
	"play": {"": "ball balloon butterfly", "baby": "rattle peekaboo bubbles blocks", "child": "ball balloon blocks crayon kite",
		"teen": "skate gamepad music dance", "adult": "juggle kite dance sing", "elder": "birdfeed kite radio knit"},
	"idle": {"": "butterfly dance sneeze hiccup", "egg": "wobble hatchpeek eggdream eggbounce",
		"baby":  "suckthumb rattle peekaboo bubbles hiccup sneeze somersault blocks",
		"child": "crayon butterfly somersault balloon blocks dance hiccup ball",
		"teen":  "music gamepad skate dance sing butterfly sneeze juggle",
		"adult": "read coffee water yoga juggle sing dance butterfly",
		"elder": "knit newspaper tea birdfeed nodoff radio water sneeze"},
	"clean":    {"": "bath shower scrub", "baby": "bath powder scrub", "elder": "bath shower powder"},
	"shake":    {"": "shakedry"},
	"medicine": {"": "spoonful pill thermo", "baby": "spoonful thermo"},
	"sleep":    {"": "blanket snot", "baby": "teddy blanket snot", "child": "teddy snot blanket", "elder": "nightcap blanket snot"},
	"wake":     {"": "stretch sunrise", "baby": "stretch spin"},
	"pat":      {"": "giggle nuzzle spin", "teen": "giggle spin dance", "elder": "nuzzle giggle yum"},
	"burst":    {"": "heartburst"},
	"pout":     {"": "pout hmph"},
	"sad":      {"": "teary raincloud sigh"},
	"cry":      {"": "sob wail"},
	"dizzy":    {"": "dizzy"},
	"no":       {"": "nope turnaway"},
	"win":      {"": "trophy confetti dance", "baby": "confetti somersault", "elder": "trophy confetti"},
	"lose":     {"": "sigh teary raincloud", "baby": "sob teary"},
	"party":    {"": "cake confetti trophy", "baby": "cake bottle confetti", "elder": "cake tea confetti"},
	"wish":     {"": "wish"},
	"surprise": {"": "wish gift rainbow mouse duckling fish ufo bloom umbrella magic treasure firefly snow"},
	// the special days of the pet's calendar
	"birthday":     {"": "cake confetti"},
	"balloon day":  {"": "balloon"},
	"splash day":   {"": "bath shower umbrella"},
	"picnic":       {"": "picnic"},
	"rainbow day":  {"": "rainbow"},
	"snow day":     {"": "snow"},
	"star night":   {"": "wish firefly"},
	"friend visit": {"": "mouse duckling"},
	"gift day":     {"": "gift"},
	"fireworks":    {"": "fireworks"},
}

// Scenes are the names of the performances for an activity at a life stage.
func Scenes(activity, stage string) []string {
	if s, ok := acts[activity][stage]; ok {
		return strings.Fields(s)
	}
	return strings.Fields(acts[activity][""])
}

var palette = map[byte]color.RGBA{
	'k': ink, 'w': white, 'p': pink, 'b': brown, 'g': leaf, 'y': gold, 'c': cream, 'v': shellTint,
	'u': {110, 180, 245, 255}, 'r': {225, 70, 85, 255}, 'o': {245, 150, 40, 255}, 's': {165, 165, 180, 255},
}

var sprites = map[string]string{
	"cookie":     ".bbb.|bbkbb|bkbbb|bbbkb|.bbb.",
	"berry":      "..g..|.ggg.|rrwrr|rrrrr|.rwr.|..r..",
	"riceball":   "...w...|..www..|.wwwww.|wwkkkww|wwkkkww",
	"bottle":     "...pp|..kkk|.wwwk|wwwwk|kkkk.",
	"bowl":       "kkkkkkk|krrrrrk|.krrrk.|..kkk..",
	"spoon":      "....ss|...ss.|..s...|.s....|s.....",
	"icecream":   ".ppp.|ppwpp|ppppp|bybyb|.byb.|..b..",
	"steam":      ".w.|w..|.w.|..w|.w.",
	"cup":        "wwwww.|wrrrwk|wwwwwk|.www..",
	"cloud":      ".ss..|swwss|swwws|.sss.",
	"heart":      ".p.p.|ppppp|.ppp.|..p..",
	"candy":      ".rwr.|rwrwr|.rwr.|..w..|..w..",
	"ball":       ".pp.|pwpp|pppp|.pp.",
	"balloon":    ".rrr.|rwrrr|rrrrr|rrrrr|.rrr.|..r..|..s..|.s...|..s..",
	"butterfly":  "pp.k.pp|pypkpyp|.ppkpp.|..pkp..",
	"kite":       "...u...|..uuu..|.uuyuu.|uuyyyuu|.uuyuu.|..uuu..|...u...|..s....|...s...|..s....",
	"rattle":     ".yy.|yuuy|.yy.|.w..|.w..",
	"bubble":     ".uu.|uw.u|u..u|.uu.",
	"hands":      ".cc..........cc.|cccc........cccc|cccc........cccc|.cc..........cc.",
	"block":      "kkkkk|kuuuk|kuwuk|kuuuk|kkkkk",
	"paper":      "wwwww|wssww|wwwww|wsssw|wwwww",
	"crayon":     "....r|...rr|..rr.|.rr..|kr...",
	"skate":      "bbbbbbbbbbbb|.ss......ss.",
	"phones":     "....kkkkkkkkkk....|..kk..........kk..|.k..............k.|.k..............k.|rr..............rr|rr..............rr|rr..............rr",
	"note":       "..kk|..ky|..k.|kkk.|kk..",
	"gamepad":    ".sssssss.|sksssssps|skkksspsp|ss.....ss",
	"spark":      "..y..|..y..|yywyy|..y..|..y..",
	"book":       "rrrrkrrrr|rwwwkwwwr|rwsskswwr|rwwwkwwwr|rrrrkrrrr",
	"flower":     ".p.|pyp|.p.|.g.|bbb|bbb",
	"can":        "..uuu.|.uuuuu|uuuuuu|u.uuu.",
	"drop":       ".u|uu|uw",
	"yarn":       ".pp.|pwpp|ppwp|.pp.",
	"needles":    "s.......s|.s.....s.|..s...s..|...ppp...|...ppp...",
	"bird":       ".uu..|ukuuy|.uuu.|..b..",
	"zed":        "www|.w.|www",
	"radio":      "......s.|.....s..|bbbbbbbb|bkkbbybb|bkkbbbbb|bbbbbbbb",
	"bang":       "kk|kk|kk|..|kk",
	"pacifier":   ".uu.|uyyu|uyyu|.uu.",
	"crack":      "k.......|.k.k....|..k.k.k.|.....k.k",
	"tub":        ".wwwwwwwwwwwwwwwwwwwwww.|kssssssssssssssssssssssk|kuuuuuuuuuuuuuuuuuuuuuuk|.kuuuuuuuuuuuuuuuuuuuuk.|..kuuuuuuuuuuuuuuuuuuk..|...kkkkkkkkkkkkkkkkkk...|...yy..............yy...",
	"duck":       "..yy..|.ykyoo|..yy..|yyyyy.|.yyyy.",
	"showerhead": "....s....|....s....|..sssss..|.sssssss.",
	"brush":      "..bbbbb|..bbbbb|bbwwwww|b.w.w.w",
	"pill":       ".rr|rrw|ww.",
	"thermo":     "........ww|..kkkkkkww|wwrrrrrk..|..kkkkkk..",
	"blanket":    "uuuuuuuuuuuuuuuuuuuu|uwuuuuwuuuuwuuuuwuuu|uuuuuuuuuuuuuuuuuuuu|uuuwuuuuwuuuuwuuuuwu|uuuuuuuuuuuuuuuuuuuu",
	"teddy":      "b...b|bbbbb|bkbkb|bbcbb|.bbb.|bbbbb|b...b",
	"nightcap":   "......ww|.....uww|...uuu..|.uuuuuu.|wwwwwwww",
	"sun":        "..y..|.yyy.|yyoyy|.yyy.|..y..",
	"anger":      ".r.r.|rr.rr|.....|rr.rr|.r.r.",
	"raincloud":  "...sss....|.sssssss..|ssssssssss|.ssssssss.",
	"trophy":     "kyyyyyk|y.yyy.y|.yyyyy.|..yyy..|...y...|..bbb..",
	"cake":       "...y....|...r....|.pppppp.|pwpwpwpp|cccccccc|pppppppp",
	"star":       "......y|yy..yyy|..yyyyy|yy..yyy|......y",
	"gift":       "..y.y..|...y...|rrryrrr|uuuyuuu|uuuyuuu|uuuyuuu",
	"rainbow":    "....rrrrrrrrrr....|..rrooooooooooorr.|.roooyyyyyyyyyooor|royyygggggggggyyyo|oyggguuuuuuuugggy.",
	"flake":      "w.w|.w.|w.w",
	"snowman":    ".kkk.|.www.|.wkw.|.rrr.|wwwww|wwkww|.www.",
	"burst":      "r..y..r|.r.y.r.|..ryr..|yyy.yyy|..ryr..|.r.y.r.|r..y..r",
	"basket":     "..bbbb..|.b....b.|bbbbbbbb|byybyybb|.bbbbbb.",
	"mouse":      "ss...|sssss|.skss|sssss.p",
	"fish":       "o..oo.|oooook|o..oo.",
	"ufo":        "...uuu...|..uwuuu..|sssssssss|.yssyssy.",
	"umbrella":   "....rrrr....|..rrwrrwrr..|.rrwrrrrwrr.|rrrrrrrrrrrr|.....ss.....",
	"wand":       "y.y|.y.|yb.|..b|...b",
	"coin":       ".yy.|ywyy|yyyy|.yy.",
	"snowball":   ".kkk.|kwwwk|kwwwk|kwwsk|.kkk.",
}

// Item draws one prop by name at x, y, bobbing with tick t.
func Item(img *image.RGBA, name string, x, y, t int) {
	place(img, prop{name, x, y, "bob"}, 0, t)
}

// place puts a sprite on the picture, moving it along its path at tick t.
func place(img *image.RGBA, p prop, i, t int) {
	rows := strings.Split(sprites[p.sprite], "|")
	x, y := p.x, p.y
	phase := t + i*13
	switch p.path {
	case "bob":
		y += phase / 15 % 2
	case "rise":
		y -= phase / 6 % 10
		x += phase / 20 % 2
	case "fall":
		y += phase / 5 % 10
	case "fly":
		x = phase/4%40 - 7
		y += int(math.Round(2 * math.Sin(float64(phase)/7)))
	case "toss":
		y -= int(math.Abs(math.Sin(float64(phase)/11)) * 14)
	case "orbit":
		for n := range 3 { // three of them circling
			a := float64(phase)/12 + float64(n)*2*math.Pi/3
			place(img, prop{p.sprite, 13 + int(11*math.Cos(a)), p.y + int(4*math.Sin(a)), ""}, n, t)
		}
		return
	case "bite": // eaten from the left, then a new one
		cut := t / 30 % 4
		for r := range rows {
			rows[r] = strings.Repeat(".", min(cut, len(rows[r]))) + rows[r][min(cut, len(rows[r])):]
		}
	}
	for dy, row := range rows {
		for dx := range len(row) {
			if c, ok := palette[row[dx]]; ok && image.Pt(x+dx, y+dy).In(img.Rect) {
				img.SetRGBA(x+dx, y+dy, c)
			}
		}
	}
}

// shift moves the whole pet for a scene at tick t.
func shift(img *image.RGBA, move string, t int) *image.RGBA {
	dx, dy := 0, 0
	mirror, turns := false, 0
	switch move {
	case "hop":
		dy = -int(math.Abs(math.Sin(float64(t)/8)) * 5)
	case "sway":
		dx = int(math.Round(2 * math.Sin(float64(t)/12)))
	case "shake":
		dx = t/4%2*2 - 1
	case "nod":
		dy = t / 30 % 2
	case "flip":
		mirror = t/20%2 == 1
	case "roll": // a tumble, then a breather
		if n := t / 8 % 12; n < 4 {
			turns = n
		}
	}
	out := image.NewRGBA(img.Rect)
	for y := range Size {
		for x := range Size {
			u, v := x-dx, y-dy
			if mirror {
				u = Size - 1 - u
			}
			for range turns {
				u, v = v, Size-1-u
			}
			if image.Pt(u, v).In(img.Rect) {
				out.SetRGBA(x, y, img.RGBAAt(u, v))
			}
		}
	}
	return out
}
