// Package letrasdiferentes converte texto comum para estilos Unicode de letras diferentes,
// molduras decorativas e normalizacao reversa em portugues.
package letrasdiferentes

import (
	"fmt"
	"strings"
	"sync"
)

// Style define um estilo tipografico Unicode.
type Style struct {
	ID       string
	Name     string
	Category string
	Upper    []string
	Lower    []string
	Digits   []string
	Reverse  bool
}

// Frame define uma moldura decorativa Unicode.
type Frame struct {
	ID    string
	Name  string
	Left  string
	Right string
}

// StyledText representa um texto convertido em um estilo especifico.
type StyledText struct {
	ID       string
	Name     string
	Category string
	Text     string
}

var styles = []Style{
	{
		ID:       "negrito",
		Name:     "Negrito",
		Category: "classica",
		Upper:    []string{"𝐀", "𝐁", "𝐂", "𝐃", "𝐄", "𝐅", "𝐆", "𝐇", "𝐈", "𝐉", "𝐊", "𝐋", "𝐌", "𝐍", "𝐎", "𝐏", "𝐐", "𝐑", "𝐒", "𝐓", "𝐔", "𝐕", "𝐖", "𝐗", "𝐘", "𝐙"},
		Lower:    []string{"𝐚", "𝐛", "𝐜", "𝐝", "𝐞", "𝐟", "𝐠", "𝐡", "𝐢", "𝐣", "𝐤", "𝐥", "𝐦", "𝐧", "𝐨", "𝐩", "𝐪", "𝐫", "𝐬", "𝐭", "𝐮", "𝐯", "𝐰", "𝐱", "𝐲", "𝐳"},
		Digits:   []string{"𝟎", "𝟏", "𝟐", "𝟑", "𝟒", "𝟓", "𝟔", "𝟕", "𝟖", "𝟗"},
		Reverse:  false,
	},
	{
		ID:       "italico",
		Name:     "Itálico",
		Category: "classica",
		Upper:    []string{"𝐴", "𝐵", "𝐶", "𝐷", "𝐸", "𝐹", "𝐺", "𝐻", "𝐼", "𝐽", "𝐾", "𝐿", "𝑀", "𝑁", "𝑂", "𝑃", "𝑄", "𝑅", "𝑆", "𝑇", "𝑈", "𝑉", "𝑊", "𝑋", "𝑌", "𝑍"},
		Lower:    []string{"𝑎", "𝑏", "𝑐", "𝑑", "𝑒", "𝑓", "𝑔", "ℎ", "𝑖", "𝑗", "𝑘", "𝑙", "𝑚", "𝑛", "𝑜", "𝑝", "𝑞", "𝑟", "𝑠", "𝑡", "𝑢", "𝑣", "𝑤", "𝑥", "𝑦", "𝑧"},
		Digits:   nil,
		Reverse:  false,
	},
	{
		ID:       "negrito-italico",
		Name:     "Negrito itálico",
		Category: "classica",
		Upper:    []string{"𝑨", "𝑩", "𝑪", "𝑫", "𝑬", "𝑭", "𝑮", "𝑯", "𝑰", "𝑱", "𝑲", "𝑳", "𝑴", "𝑵", "𝑶", "𝑷", "𝑸", "𝑹", "𝑺", "𝑻", "𝑼", "𝑽", "𝑾", "𝑿", "𝒀", "𝒁"},
		Lower:    []string{"𝒂", "𝒃", "𝒄", "𝒅", "𝒆", "𝒇", "𝒈", "𝒉", "𝒊", "𝒋", "𝒌", "𝒍", "𝒎", "𝒏", "𝒐", "𝒑", "𝒒", "𝒓", "𝒔", "𝒕", "𝒖", "𝒗", "𝒘", "𝒙", "𝒚", "𝒛"},
		Digits:   nil,
		Reverse:  false,
	},
	{
		ID:       "sans-negrito",
		Name:     "Sans negrito",
		Category: "classica",
		Upper:    []string{"𝗔", "𝗕", "𝗖", "𝗗", "𝗘", "𝗙", "𝗚", "𝗛", "𝗜", "𝗝", "𝗞", "𝗟", "𝗠", "𝗡", "𝗢", "𝗣", "𝗤", "𝗥", "𝗦", "𝗧", "𝗨", "𝗩", "𝗪", "𝗫", "𝗬", "𝗭"},
		Lower:    []string{"𝗮", "𝗯", "𝗰", "𝗱", "𝗲", "𝗳", "𝗴", "𝗵", "𝗶", "𝗷", "𝗸", "𝗹", "𝗺", "𝗻", "𝗼", "𝗽", "𝗾", "𝗿", "𝘀", "𝘁", "𝘂", "𝘃", "𝘄", "𝘅", "𝘆", "𝘇"},
		Digits:   []string{"𝟬", "𝟭", "𝟮", "𝟯", "𝟰", "𝟱", "𝟲", "𝟳", "𝟴", "𝟵"},
		Reverse:  false,
	},
	{
		ID:       "sans-italico",
		Name:     "Sans itálico",
		Category: "classica",
		Upper:    []string{"𝘈", "𝘉", "𝘊", "𝘋", "𝘌", "𝘍", "𝘎", "𝘏", "𝘐", "𝘑", "𝘒", "𝘓", "𝘔", "𝘕", "𝘖", "𝘗", "𝘘", "𝘙", "𝘚", "𝘛", "𝘜", "𝘝", "𝘞", "𝘟", "𝘠", "𝘡"},
		Lower:    []string{"𝘢", "𝘣", "𝘤", "𝘥", "𝘦", "𝘧", "𝘨", "𝘩", "𝘪", "𝘫", "𝘬", "𝘭", "𝘮", "𝘯", "𝘰", "𝘱", "𝘲", "𝘳", "𝘴", "𝘵", "𝘶", "𝘷", "𝘸", "𝘹", "𝘺", "𝘻"},
		Digits:   nil,
		Reverse:  false,
	},
	{
		ID:       "sans-negrito-italico",
		Name:     "Sans negrito itálico",
		Category: "classica",
		Upper:    []string{"𝘼", "𝘽", "𝘾", "𝘿", "𝙀", "𝙁", "𝙂", "𝙃", "𝙄", "𝙅", "𝙆", "𝙇", "𝙈", "𝙉", "𝙊", "𝙋", "𝙌", "𝙍", "𝙎", "𝙏", "𝙐", "𝙑", "𝙒", "𝙓", "𝙔", "𝙕"},
		Lower:    []string{"𝙖", "𝙗", "𝙘", "𝙙", "𝙚", "𝙛", "𝙜", "𝙝", "𝙞", "𝙟", "𝙠", "𝙡", "𝙢", "𝙣", "𝙤", "𝙥", "𝙦", "𝙧", "𝙨", "𝙩", "𝙪", "𝙫", "𝙬", "𝙭", "𝙮", "𝙯"},
		Digits:   nil,
		Reverse:  false,
	},
	{
		ID:       "monoespacada",
		Name:     "Monoespaçada",
		Category: "classica",
		Upper:    []string{"𝙰", "𝙱", "𝙲", "𝙳", "𝙴", "𝙵", "𝙶", "𝙷", "𝙸", "𝙹", "𝙺", "𝙻", "𝙼", "𝙽", "𝙾", "𝙿", "𝚀", "𝚁", "𝚂", "𝚃", "𝚄", "𝚅", "𝚆", "𝚇", "𝚈", "𝚉"},
		Lower:    []string{"𝚊", "𝚋", "𝚌", "𝚍", "𝚎", "𝚏", "𝚐", "𝚑", "𝚒", "𝚓", "𝚔", "𝚕", "𝚖", "𝚗", "𝚘", "𝚙", "𝚚", "𝚛", "𝚜", "𝚝", "𝚞", "𝚟", "𝚠", "𝚡", "𝚢", "𝚣"},
		Digits:   []string{"𝟶", "𝟷", "𝟸", "𝟹", "𝟺", "𝟻", "𝟼", "𝟽", "𝟾", "𝟿"},
		Reverse:  false,
	},
	{
		ID:       "cursiva",
		Name:     "Cursiva",
		Category: "cursiva",
		Upper:    []string{"𝒜", "ℬ", "𝒞", "𝒟", "ℰ", "ℱ", "𝒢", "ℋ", "ℐ", "𝒥", "𝒦", "ℒ", "ℳ", "𝒩", "𝒪", "𝒫", "𝒬", "ℛ", "𝒮", "𝒯", "𝒰", "𝒱", "𝒲", "𝒳", "𝒴", "𝒵"},
		Lower:    []string{"𝒶", "𝒷", "𝒸", "𝒹", "ℯ", "𝒻", "ℊ", "𝒽", "𝒾", "𝒿", "𝓀", "𝓁", "𝓂", "𝓃", "ℴ", "𝓅", "𝓆", "𝓇", "𝓈", "𝓉", "𝓊", "𝓋", "𝓌", "𝓍", "𝓎", "𝓏"},
		Digits:   nil,
		Reverse:  false,
	},
	{
		ID:       "cursiva-negrito",
		Name:     "Cursiva negrito",
		Category: "cursiva",
		Upper:    []string{"𝓐", "𝓑", "𝓒", "𝓓", "𝓔", "𝓕", "𝓖", "𝓗", "𝓘", "𝓙", "𝓚", "𝓛", "𝓜", "𝓝", "𝓞", "𝓟", "𝓠", "𝓡", "𝓢", "𝓣", "𝓤", "𝓥", "𝓦", "𝓧", "𝓨", "𝓩"},
		Lower:    []string{"𝓪", "𝓫", "𝓬", "𝓭", "𝓮", "𝓯", "𝓰", "𝓱", "𝓲", "𝓳", "𝓴", "𝓵", "𝓶", "𝓷", "𝓸", "𝓹", "𝓺", "𝓻", "𝓼", "𝓽", "𝓾", "𝓿", "𝔀", "𝔁", "𝔂", "𝔃"},
		Digits:   nil,
		Reverse:  false,
	},
	{
		ID:       "gotica",
		Name:     "Gótica",
		Category: "gotica",
		Upper:    []string{"𝔄", "𝔅", "ℭ", "𝔇", "𝔈", "𝔉", "𝔊", "ℌ", "ℑ", "𝔍", "𝔎", "𝔏", "𝔐", "𝔑", "𝔒", "𝔓", "𝔔", "ℜ", "𝔖", "𝔗", "𝔘", "𝔙", "𝔚", "𝔛", "𝔜", "ℨ"},
		Lower:    []string{"𝔞", "𝔟", "𝔠", "𝔡", "𝔢", "𝔣", "𝔤", "𝔥", "𝔦", "𝔧", "𝔨", "𝔩", "𝔪", "𝔫", "𝔬", "𝔭", "𝔮", "𝔯", "𝔰", "𝔱", "𝔲", "𝔳", "𝔴", "𝔵", "𝔶", "𝔷"},
		Digits:   nil,
		Reverse:  false,
	},
	{
		ID:       "gotica-negrito",
		Name:     "Gótica negrito",
		Category: "gotica",
		Upper:    []string{"𝕬", "𝕭", "𝕮", "𝕯", "𝕰", "𝕱", "𝕲", "𝕳", "𝕴", "𝕵", "𝕶", "𝕷", "𝕸", "𝕹", "𝕺", "𝕻", "𝕼", "𝕽", "𝕾", "𝕿", "𝖀", "𝖁", "𝖂", "𝖃", "𝖄", "𝖅"},
		Lower:    []string{"𝖆", "𝖇", "𝖈", "𝖉", "𝖊", "𝖋", "𝖌", "𝖍", "𝖎", "𝖏", "𝖐", "𝖑", "𝖒", "𝖓", "𝖔", "𝖕", "𝖖", "𝖗", "𝖘", "𝖙", "𝖚", "𝖛", "𝖜", "𝖝", "𝖞", "𝖟"},
		Digits:   nil,
		Reverse:  false,
	},
	{
		ID:       "contorno",
		Name:     "Contorno (double struck)",
		Category: "decorada",
		Upper:    []string{"𝔸", "𝔹", "ℂ", "𝔻", "𝔼", "𝔽", "𝔾", "ℍ", "𝕀", "𝕁", "𝕂", "𝕃", "𝕄", "ℕ", "𝕆", "ℙ", "ℚ", "ℝ", "𝕊", "𝕋", "𝕌", "𝕍", "𝕎", "𝕏", "𝕐", "ℤ"},
		Lower:    []string{"𝕒", "𝕓", "𝕔", "𝕕", "𝕖", "𝕗", "𝕘", "𝕙", "𝕚", "𝕛", "𝕜", "𝕝", "𝕞", "𝕟", "𝕠", "𝕡", "𝕢", "𝕣", "𝕤", "𝕥", "𝕦", "𝕧", "𝕨", "𝕩", "𝕪", "𝕫"},
		Digits:   []string{"𝟘", "𝟙", "𝟚", "𝟛", "𝟜", "𝟝", "𝟞", "𝟟", "𝟠", "𝟡"},
		Reverse:  false,
	},
	{
		ID:       "bolha",
		Name:     "Bolha",
		Category: "decorada",
		Upper:    []string{"Ⓐ", "Ⓑ", "Ⓒ", "Ⓓ", "Ⓔ", "Ⓕ", "Ⓖ", "Ⓗ", "Ⓘ", "Ⓙ", "Ⓚ", "Ⓛ", "Ⓜ", "Ⓝ", "Ⓞ", "Ⓟ", "Ⓠ", "Ⓡ", "Ⓢ", "Ⓣ", "Ⓤ", "Ⓥ", "Ⓦ", "Ⓧ", "Ⓨ", "Ⓩ"},
		Lower:    []string{"ⓐ", "ⓑ", "ⓒ", "ⓓ", "ⓔ", "ⓕ", "ⓖ", "ⓗ", "ⓘ", "ⓙ", "ⓚ", "ⓛ", "ⓜ", "ⓝ", "ⓞ", "ⓟ", "ⓠ", "ⓡ", "ⓢ", "ⓣ", "ⓤ", "ⓥ", "ⓦ", "ⓧ", "ⓨ", "ⓩ"},
		Digits:   []string{"⓪", "①", "②", "③", "④", "⑤", "⑥", "⑦", "⑧", "⑨"},
		Reverse:  false,
	},
	{
		ID:       "bolha-escura",
		Name:     "Bolha escura",
		Category: "decorada",
		Upper:    []string{"🅐", "🅑", "🅒", "🅓", "🅔", "🅕", "🅖", "🅗", "🅘", "🅙", "🅚", "🅛", "🅜", "🅝", "🅞", "🅟", "🅠", "🅡", "🅢", "🅣", "🅤", "🅥", "🅦", "🅧", "🅨", "🅩"},
		Lower:    []string{"🅐", "🅑", "🅒", "🅓", "🅔", "🅕", "🅖", "🅗", "🅘", "🅙", "🅚", "🅛", "🅜", "🅝", "🅞", "🅟", "🅠", "🅡", "🅢", "🅣", "🅤", "🅥", "🅦", "🅧", "🅨", "🅩"},
		Digits:   []string{"⓿", "❶", "❷", "❸", "❹", "❺", "❻", "❼", "❽", "❾"},
		Reverse:  false,
	},
	{
		ID:       "quadrada",
		Name:     "Quadrada",
		Category: "decorada",
		Upper:    []string{"🄰", "🄱", "🄲", "🄳", "🄴", "🄵", "🄶", "🄷", "🄸", "🄹", "🄺", "🄻", "🄼", "🄽", "🄾", "🄿", "🅀", "🅁", "🅂", "🅃", "🅄", "🅅", "🅆", "🅇", "🅈", "🅉"},
		Lower:    []string{"🄰", "🄱", "🄲", "🄳", "🄴", "🄵", "🄶", "🄷", "🄸", "🄹", "🄺", "🄻", "🄼", "🄽", "🄾", "🄿", "🅀", "🅁", "🅂", "🅃", "🅄", "🅅", "🅆", "🅇", "🅈", "🅉"},
		Digits:   nil,
		Reverse:  false,
	},
	{
		ID:       "quadrada-escura",
		Name:     "Quadrada escura",
		Category: "decorada",
		Upper:    []string{"🅰", "🅱", "🅲", "🅳", "🅴", "🅵", "🅶", "🅷", "🅸", "🅹", "🅺", "🅻", "🅼", "🅽", "🅾", "🅿", "🆀", "🆁", "🆂", "🆃", "🆄", "🆅", "🆆", "🆇", "🆈", "🆉"},
		Lower:    []string{"🅰", "🅱", "🅲", "🅳", "🅴", "🅵", "🅶", "🅷", "🅸", "🅹", "🅺", "🅻", "🅼", "🅽", "🅾", "🅿", "🆀", "🆁", "🆂", "🆃", "🆄", "🆅", "🆆", "🆇", "🆈", "🆉"},
		Digits:   nil,
		Reverse:  false,
	},
	{
		ID:       "larga",
		Name:     "Larga (fullwidth)",
		Category: "decorada",
		Upper:    []string{"Ａ", "Ｂ", "Ｃ", "Ｄ", "Ｅ", "Ｆ", "Ｇ", "Ｈ", "Ｉ", "Ｊ", "Ｋ", "Ｌ", "Ｍ", "Ｎ", "Ｏ", "Ｐ", "Ｑ", "Ｒ", "Ｓ", "Ｔ", "Ｕ", "Ｖ", "Ｗ", "Ｘ", "Ｙ", "Ｚ"},
		Lower:    []string{"ａ", "ｂ", "ｃ", "ｄ", "ｅ", "ｆ", "ｇ", "ｈ", "ｉ", "ｊ", "ｋ", "ｌ", "ｍ", "ｎ", "ｏ", "ｐ", "ｑ", "ｒ", "ｓ", "ｔ", "ｕ", "ｖ", "ｗ", "ｘ", "ｙ", "ｚ"},
		Digits:   []string{"０", "１", "２", "３", "４", "５", "６", "７", "８", "９"},
		Reverse:  false,
	},
	{
		ID:       "pequenas",
		Name:     "Pequenas maiúsculas",
		Category: "pequenas",
		Upper:    []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"},
		Lower:    []string{"ᴀ", "ʙ", "ᴄ", "ᴅ", "ᴇ", "ꜰ", "ɢ", "ʜ", "ɪ", "ᴊ", "ᴋ", "ʟ", "ᴍ", "ɴ", "ᴏ", "ᴘ", "ǫ", "ʀ", "ꜱ", "ᴛ", "ᴜ", "ᴠ", "ᴡ", "x", "ʏ", "ᴢ"},
		Digits:   nil,
		Reverse:  false,
	},
	{
		ID:       "invertida",
		Name:     "Invertida",
		Category: "especial",
		Upper:    []string{"∀", "ꓭ", "Ɔ", "ꓷ", "Ǝ", "Ⅎ", "⅁", "H", "I", "ſ", "ꓘ", "˥", "W", "N", "O", "Ԁ", "Ό", "ꓤ", "S", "⊥", "∩", "Λ", "M", "X", "⅄", "Z"},
		Lower:    []string{"ɐ", "q", "ɔ", "p", "ǝ", "ɟ", "ƃ", "ɥ", "ᴉ", "ɾ", "ʞ", "l", "ɯ", "u", "o", "d", "b", "ɹ", "s", "ʇ", "n", "ʌ", "ʍ", "x", "ʎ", "z"},
		Digits:   nil,
		Reverse:  true,
	},
	{
		ID:       "parenteses",
		Name:     "Entre parênteses",
		Category: "especial",
		Upper:    []string{"🄐", "🄑", "🄒", "🄓", "🄔", "🄕", "🄖", "🄗", "🄘", "🄙", "🄚", "🄛", "🄜", "🄝", "🄞", "🄟", "🄠", "🄡", "🄢", "🄣", "🄤", "🄥", "🄦", "🄧", "🄨", "🄩"},
		Lower:    []string{"⒜", "⒝", "⒞", "⒟", "⒠", "⒡", "⒢", "⒣", "⒤", "⒥", "⒦", "⒧", "⒨", "⒩", "⒪", "⒫", "⒬", "⒭", "⒮", "⒯", "⒰", "⒱", "⒲", "⒳", "⒴", "⒵"},
		Digits:   []string{"0", "⑴", "⑵", "⑶", "⑷", "⑸", "⑹", "⑺", "⑻", "⑼"},
		Reverse:  false,
	},
}

var frames = []Frame{
	{ID: "asas", Name: "Asas", Left: "꧁", Right: "꧂"},
	{ID: "estrelas", Name: "Estrelas", Left: "★彡", Right: "彡★"},
	{ID: "coroa", Name: "Coroa", Left: "♛ ", Right: " ♛"},
	{ID: "colchetes", Name: "Colchetes", Left: "『", Right: "』"},
	{ID: "coracoes", Name: "Corações", Left: "❤ ", Right: " ❤"},
	{ID: "raio", Name: "Raio", Left: "⚡", Right: "⚡"},
	{ID: "espadas", Name: "Espadas", Left: "⚔ ", Right: " ⚔"},
	{ID: "ondas", Name: "Ondas", Left: "〜", Right: "〜"},
	{ID: "brilho", Name: "Brilho", Left: "✧ ", Right: " ✧"},
	{ID: "tribal", Name: "Tribal", Left: "▄︻デ", Right: "══━一"},
}

// ListStyles retorna todos os estilos disponiveis.
func ListStyles() []Style {
	out := make([]Style, len(styles))
	copy(out, styles)
	return out
}

// ListFrames retorna todas as molduras decorativas disponiveis.
func ListFrames() []Frame {
	out := make([]Frame, len(frames))
	copy(out, frames)
	return out
}

func mapRune(r rune, s Style) string {
	if r >= 'A' && r <= 'Z' {
		return s.Upper[r-'A']
	}
	if r >= 'a' && r <= 'z' {
		return s.Lower[r-'a']
	}
	if len(s.Digits) == 10 && r >= '0' && r <= '9' {
		return s.Digits[r-'0']
	}
	return string(r)
}

// Stylize converte texto para o estilo Unicode especificado por styleID.
func Stylize(text, styleID string) (string, error) {
	if text == "" {
		return "", nil
	}
	if styleID == "" {
		styleID = "negrito"
	}
	var target *Style
	for i := range styles {
		if styles[i].ID == styleID {
			target = &styles[i]
			break
		}
	}
	if target == nil {
		return "", fmt.Errorf("estilo desconhecido: %s", styleID)
	}
	parts := make([]string, 0, len(text))
	for _, r := range text {
		parts = append(parts, mapRune(r, *target))
	}
	if target.Reverse {
		for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
			parts[i], parts[j] = parts[j], parts[i]
		}
	}
	return strings.Join(parts, ""), nil
}

// AllStyles converte texto para todos os estilos disponiveis.
func AllStyles(text string) []StyledText {
	out := make([]StyledText, 0, len(styles))
	for _, s := range styles {
		converted, _ := Stylize(text, s.ID)
		out = append(out, StyledText{
			ID:       s.ID,
			Name:     s.Name,
			Category: s.Category,
			Text:     converted,
		})
	}
	return out
}

// WrapFrame envolve texto com a moldura decorativa identificada por frameID.
func WrapFrame(text, frameID string) (string, error) {
	for _, f := range frames {
		if f.ID == frameID {
			return f.Left + text + f.Right, nil
		}
	}
	return "", fmt.Errorf("moldura desconhecida: %s", frameID)
}

var (
	reverseOnce sync.Once
	reverseMap  map[string]string
)

func getReverseMap() map[string]string {
	reverseOnce.Do(func() {
		reverseMap = make(map[string]string)
		for _, s := range styles {
			if s.ID == "pequenas" {
				for i, g := range s.Lower {
					if _, exists := reverseMap[g]; !exists {
						reverseMap[g] = string(rune('a' + i))
					}
				}
				continue
			}
			for i, g := range s.Upper {
				plain := string(rune('A' + i))
				if g != plain {
					if _, exists := reverseMap[g]; !exists {
						reverseMap[g] = plain
					}
				}
			}
			for i, g := range s.Lower {
				plain := string(rune('a' + i))
				if g != plain {
					if _, exists := reverseMap[g]; !exists {
						reverseMap[g] = plain
					}
				}
			}
			for i, g := range s.Digits {
				if _, exists := reverseMap[g]; !exists {
					reverseMap[g] = string(rune('0' + i))
				}
			}
		}
	})
	return reverseMap
}

// Normalize converte texto estilizado em Unicode de volta para letras ASCII comuns.
func Normalize(text string) string {
	if text == "" {
		return ""
	}
	rm := getReverseMap()
	var b strings.Builder
	for _, r := range text {
		ch := string(r)
		if plain, ok := rm[ch]; ok {
			b.WriteString(plain)
		} else {
			b.WriteString(ch)
		}
	}
	return b.String()
}
