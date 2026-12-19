package editing

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// emojiShortcodes maps GitHub-style emoji names (lowercase) to their
// characters. The map is the app's own small table; it adds no dependency and
// only ever rewrites source when a typed closing colon follows one of these
// exact names.
var emojiShortcodes = map[string]string{
	"+1":                           "👍",
	"-1":                           "👎",
	"100":                          "💯",
	"angry":                        "😠",
	"anguished":                    "😨",
	"apple":                        "🍎",
	"avocado":                      "🥑",
	"baby":                         "👶",
	"balloon":                      "🎈",
	"banana":                       "🍌",
	"bat":                          "🦇",
	"bear":                         "🐻",
	"beer":                         "🍺",
	"beers":                        "🍻",
	"bell":                         "🔔",
	"bike":                         "🚲",
	"bird":                         "🐦",
	"birthday":                     "🎂",
	"blossom":                      "🌼",
	"blue_heart":                   "💙",
	"blush":                        "😊",
	"book":                         "📖",
	"books":                        "📚",
	"boom":                         "💥",
	"brain":                        "🧠",
	"bread":                        "🍞",
	"broken_heart":                 "💔",
	"bug":                          "🐛",
	"bulb":                         "💡",
	"burger":                       "🍔",
	"butterfly":                    "🦋",
	"cake":                         "🍰",
	"call_me_hand":                 "🤙",
	"camel":                        "🐫",
	"candy":                        "🍬",
	"carrot":                       "🥕",
	"cat":                          "🐱",
	"cat2":                         "🐈",
	"cheese":                       "🧀",
	"cherry":                       "🍒",
	"chicken":                      "🐔",
	"clap":                         "👏",
	"clown_face":                   "🤡",
	"cloud":                        "☁️",
	"clover":                       "🍀",
	"coffee":                       "☕",
	"cold_sweat":                   "😰",
	"computer":                     "💻",
	"confetti_ball":                "🎊",
	"confounded":                   "😖",
	"confused":                     "😕",
	"construction":                 "🚧",
	"cookie":                       "🍪",
	"cool":                         "😎",
	"corn":                         "🌽",
	"cow":                          "🐮",
	"cowboy_hat_face":              "🤠",
	"crab":                         "🦀",
	"crayon":                       "🖍️",
	"crescent_moon":                "🌙",
	"crocodile":                    "🐊",
	"crown":                        "👑",
	"cry":                          "😢",
	"crying_cat_face":              "😿",
	"cupid":                        "💘",
	"dart":                         "🎯",
	"deciduous_tree":               "🌳",
	"desktop_computer":             "🖥️",
	"dizzy":                        "💫",
	"dizzy_face":                   "😵",
	"dog":                          "🐶",
	"dog2":                         "🐕",
	"dolphin":                      "🐬",
	"dollar":                       "💵",
	"dragon":                       "🐉",
	"droplet":                      "💧",
	"duck":                         "🦆",
	"eagle":                        "🦅",
	"earth_africa":                 "🌍",
	"earth_americas":               "🌎",
	"earth_asia":                   "🌏",
	"egg":                          "🥚",
	"elephant":                     "🐘",
	"email":                        "📧",
	"envelope":                     "✉️",
	"evergreen_tree":               "🌲",
	"exploding_head":               "🤯",
	"expressionless":               "😑",
	"eyes":                         "👀",
	"face_with_thermometer":        "🤒",
	"fallen_leaf":                  "🍂",
	"fast_forward":                 "⏩",
	"fire":                         "🔥",
	"fish":                         "🐟",
	"fist":                         "✊",
	"fist_raised":                  "✊",
	"flag_cn":                      "🇨🇳",
	"flag_jp":                      "🇯🇵",
	"flag_kr":                      "🇰🇷",
	"flag_us":                      "🇺🇸",
	"flushed":                      "😳",
	"four_leaf_clover":             "🍀",
	"fox_face":                     "🦊",
	"fries":                        "🍟",
	"frog":                         "🐸",
	"frowning":                     "😦",
	"full_moon":                    "🌕",
	"gem":                          "💎",
	"gift":                         "🎁",
	"gift_heart":                   "💝",
	"globe_with_meridians":         "🌐",
	"goat":                         "🐐",
	"green_heart":                  "💚",
	"grapes":                       "🍇",
	"grin":                         "😁",
	"grinning":                     "😀",
	"guardsman":                    "💂",
	"hamburger":                    "🍔",
	"hammer":                       "🔨",
	"hamster":                      "🐹",
	"hand":                         "✋",
	"handshake":                    "🤝",
	"hatching_chick":               "🐣",
	"heart":                        "❤️",
	"heart_eyes":                   "😍",
	"heart_eyes_cat":               "😻",
	"heartbeat":                    "💓",
	"heartpulse":                   "💗",
	"herb":                         "🌿",
	"hibiscus":                     "🌺",
	"high_heel":                    "👠",
	"honey_pot":                    "🍯",
	"horse":                        "🐴",
	"hourglass":                    "⌛",
	"house":                        "🏠",
	"hugging_face":                 "🤗",
	"ice_cream":                    "🍦",
	"icecream":                     "🍨",
	"inbox_tray":                   "📥",
	"innocent":                     "😇",
	"iphone":                       "📱",
	"joy":                          "😂",
	"joy_cat":                      "😹",
	"key":                          "🔑",
	"keyboard":                     "⌨️",
	"kiss":                         "💋",
	"kissing":                      "😗",
	"kissing_closed_eyes":          "😚",
	"kissing_heart":                "😘",
	"kissing_smiling_eyes":         "😙",
	"koala":                        "🐨",
	"large_blue_circle":            "🔵",
	"large_red_circle":             "🔴",
	"laughing":                     "😆",
	"leaves":                       "🍃",
	"lemon":                        "🍋",
	"link":                         "🔗",
	"lion":                         "🦁",
	"lizard":                       "🦎",
	"lock":                         "🔒",
	"loud_sound":                   "🔊",
	"loudspeaker":                  "📢",
	"mag":                          "🔍",
	"mag_right":                    "🔎",
	"maple_leaf":                   "🍁",
	"mask":                         "😷",
	"medal":                        "🏅",
	"memo":                         "📝",
	"moneybag":                     "💰",
	"monkey":                       "🐒",
	"monkey_face":                  "🐵",
	"moon":                         "🌔",
	"mouse":                        "🐭",
	"mouth":                        "👄",
	"muscle":                       "💪",
	"mushroom":                     "🍄",
	"musical_note":                 "🎵",
	"neutral_face":                 "😐",
	"new_moon":                     "🌑",
	"no_entry":                     "⛔",
	"no_entry_sign":                "🚫",
	"notes":                        "🎶",
	"octopus":                      "🐙",
	"ok_hand":                      "👌",
	"older_man":                    "👴",
	"older_woman":                  "👵",
	"open_hands":                   "👐",
	"orange_heart":                 "🧡",
	"outbox_tray":                  "📤",
	"owl":                          "🦉",
	"package":                      "📦",
	"palm_tree":                    "🌴",
	"panda_face":                   "🐼",
	"paperclip":                    "📎",
	"party_popper":                 "🎉",
	"paw_prints":                   "🐾",
	"peach":                        "🍑",
	"pencil":                       "📝",
	"pencil2":                      "✏️",
	"penguin":                      "🐧",
	"phone":                        "☎️",
	"pig":                          "🐷",
	"pig_nose":                     "🐽",
	"pizza":                        "🍕",
	"point_down":                   "👇",
	"point_left":                   "👈",
	"point_right":                  "👉",
	"point_up":                     "☝️",
	"police_car":                   "🚓",
	"pray":                         "🙏",
	"purple_heart":                 "💜",
	"rabbit":                       "🐰",
	"rabbit2":                      "🐇",
	"rainbow":                      "🌈",
	"raised_hand":                  "✋",
	"raised_hands":                 "🙌",
	"rage":                         "😡",
	"rain_cloud":                   "🌧️",
	"red_circle":                   "🔴",
	"relaxed":                      "☺️",
	"relieved":                     "😌",
	"repeat":                       "🔁",
	"revolving_hearts":             "💞",
	"rewind":                       "⏪",
	"rocket":                       "🚀",
	"rofl":                         "🤣",
	"rose":                         "🌹",
	"rosette":                      "🏵️",
	"rotating_light":               "🚨",
	"runner":                       "🏃",
	"sad":                          "😞",
	"sake":                         "🍶",
	"satisfied":                    "😆",
	"scissors":                     "✂️",
	"scream":                       "😱",
	"scream_cat":                   "🙀",
	"scream_face":                  "😱",
	"see_no_evil":                  "🙈",
	"seedling":                     "🌱",
	"shark":                        "🦈",
	"shell":                        "🐚",
	"shield":                       "🛡️",
	"ship":                         "🚢",
	"shrug":                        "🤷",
	"skull":                        "💀",
	"sleeping":                     "😴",
	"sleepy":                       "😪",
	"slightly_smiling_face":        "🙂",
	"smile":                        "😄",
	"smile_cat":                    "😸",
	"smiley":                       "😃",
	"smiley_cat":                   "😺",
	"smiling_imp":                  "😈",
	"smirk":                        "😏",
	"smirk_cat":                    "😼",
	"smoking":                      "🚬",
	"snail":                        "🐌",
	"snake":                        "🐍",
	"snowflake":                    "❄️",
	"snowman":                      "⛄",
	"sob":                          "😭",
	"sparkle":                      "❇️",
	"sparkles":                     "✨",
	"sparkling_heart":              "💖",
	"speak_no_evil":                "🙊",
	"speech_balloon":               "💬",
	"spider":                       "🕷️",
	"sponge":                       "🧽",
	"star":                         "⭐",
	"star2":                        "🌟",
	"stars":                        "🌠",
	"strawberry":                   "🍓",
	"stuck_out_tongue":             "😛",
	"stuck_out_tongue_closed_eyes": "😝",
	"stuck_out_tongue_winking_eye": "😜",
	"sun":                          "☀️",
	"sun_with_face":                "🌞",
	"sunflower":                    "🌻",
	"sunglasses":                   "😎",
	"sunny":                        "☀️",
	"sweat":                        "😓",
	"sweat_smile":                  "😅",
	"tada":                         "🎉",
	"tea":                          "🍵",
	"thinking":                     "🤔",
	"thought_balloon":              "💭",
	"tiger":                        "🐯",
	"tiger2":                       "🐅",
	"thumbsdown":                   "👎",
	"thumbsup":                     "👍",
	"tired_face":                   "😫",
	"tm":                           "™️",
	"tomato":                       "🍅",
	"trophy":                       "🏆",
	"tropical_fish":                "🐠",
	"truck":                        "🚚",
	"tulip":                        "🌷",
	"turtle":                       "🐢",
	"umbrella":                     "☔",
	"unicorn":                      "🦄",
	"unlock":                       "🔓",
	"v":                            "✌️",
	"watermelon":                   "🍉",
	"wave":                         "👋",
	"warning":                      "⚠️",
	"wink":                         "😉",
	"wolf":                         "🐺",
	"worried":                      "😟",
	"white_check_mark":             "✅",
	"heavy_check_mark":             "✔️",
	"x":                            "❌",
	"yellow_heart":                 "💛",
	"yum":                          "😋",
	"zap":                          "⚡",
	"zzz":                          "💤",
}

// EmojiShortcode returns the character for a shortcode name (case-insensitive).
func EmojiShortcode(name string) (string, bool) {
	e, ok := emojiShortcodes[strings.ToLower(name)]
	return e, ok
}

func emojiNameByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '+' || c == '-'
}

// EmojiRange reports the range of a shortcode ending at caret in buf, without
// the closing colon that has not been inserted yet. It returns the opening
// colon offset and the replacement character.
func EmojiRange(buf *editor.Buffer, caret int) (start int, emoji string, ok bool) {
	if buf == nil || caret <= 1 || caret > buf.Len() {
		return 0, "", false
	}
	text := buf.String()
	i := caret - 1
	for i >= 0 && caret-1-i < 32 && emojiNameByte(text[i]) {
		i--
	}
	if i < 0 || text[i] != ':' {
		return 0, "", false
	}
	e, found := EmojiShortcode(text[i+1 : caret])
	if !found {
		return 0, "", false
	}
	return i, e, true
}

// maxShortcodeTail bounds the bytes inspected before a typed closing colon:
// 32 name bytes plus the opening colon.
const maxShortcodeTail = 33

// InsertEmojiForInput handles a typed text chunk ending in the closing colon
// of a known shortcode. It inserts the chunk as the editor would (one undo
// step), then replaces the complete ":name:" with the emoji as the next, so
// one undo restores the typed ":name:" and a second removes the typed chunk.
// A non-empty selection, unknown name or input not ending in the closing
// colon of a shortcode is left to the editor.
func InsertEmojiForInput(buf *editor.Buffer, sel editor.Selection, text string) (editor.Selection, bool) {
	if buf == nil || !sel.Empty() || text == "" || !strings.HasSuffix(text, ":") {
		return sel, false
	}
	caret := sel.Head
	if caret < 0 || caret > buf.Len() {
		return sel, false
	}
	tail := text[:len(text)-1]
	need := maxShortcodeTail - len(tail)
	if need < 0 {
		need = 0
	}
	if need > 0 && need > caret {
		need = caret
	}
	bpre := ""
	if need > 0 {
		bpre = buf.Slice(caret-need, caret)
	}
	// Keep only the last maxShortcodeTail bytes of the combined tail.
	combined := bpre + tail
	if len(combined) > maxShortcodeTail {
		combined = combined[len(combined)-maxShortcodeTail:]
	}
	i := len(combined)
	for i > 0 && len(combined)-i <= 32 && emojiNameByte(combined[i-1]) {
		i--
	}
	if i == 0 || i == len(combined) || combined[i-1] != ':' {
		return sel, false
	}
	emoji, ok := EmojiShortcode(combined[i:])
	if !ok {
		return sel, false
	}
	nameLen := len(combined) - i
	// The shortcode's opening colon is nameLen+1 bytes before the end of the
	// combined tail; map that into the buffer after inserting text.
	start := caret + len(text) - 1 - nameLen - 1
	if start < 0 {
		return sel, false
	}
	buf.Edit(editor.Edit{Start: caret, End: caret, Text: text})
	buf.Edit(editor.Edit{Start: start, End: caret + len(text), Text: emoji})
	at := start + len(emoji)
	return editor.Selection{Anchor: at, Head: at}, true
}

// InsertEmojiBeforeTypedColon is the single-colon form used by callers that
// feed the closing colon directly.
func InsertEmojiBeforeTypedColon(buf *editor.Buffer, sel editor.Selection) (editor.Selection, bool) {
	return InsertEmojiForInput(buf, sel, ":")
}
