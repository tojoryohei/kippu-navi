package usecase

import (
	"calculation-engine/internal/ticket/graph"
	"sync"
	"sync/atomic"
)

// PathCorrector は経路（駅IDの配列）を受け取り、ルールに従って補正した新しい経路を返します。
type PathCorrector interface {
	Correct(path []int, g graph.Graph) ([]int, error)
}

// preShinkansenPathCorrector は、通常の経路補正結果と、
// 新幹線展開直前の経路を返す内部インターフェースです。
// 有効日数の大都市近郊区間判定では、後段の新幹線展開後の経路を使いません。
type preShinkansenPathCorrector interface {
	correctWithPreShinkansenPath(path, source []int, g graph.Graph) (corrected []int, before []int, found bool, err error)
}

// PipelineCorrector は複数の Corrector を順番に適用します。
type PipelineCorrector struct {
	correctors []PathCorrector
}

func NewPipelineCorrector(correctors ...PathCorrector) *PipelineCorrector {
	return &PipelineCorrector{correctors: correctors}
}

func (p *PipelineCorrector) Correct(path []int, g graph.Graph) ([]int, error) {
	return p.correctWithSource(path, path, g)
}

func (p *PipelineCorrector) correctWithSource(path, source []int, g graph.Graph) ([]int, error) {
	currentPath := path
	var err error
	for _, c := range p.correctors {
		currentPath, err = correctWithSourcePath(c, currentPath, source, g)
		if err != nil {
			return nil, err
		}
	}
	return currentPath, nil
}

// correctWithPreShinkansenPath はパイプラインを実行しながら、
// ShinkansenOverlapCorrectorの直前の経路を記録します。
// 同じ処理を含む入れ子のパイプラインにも対応します。
func (p *PipelineCorrector) correctWithPreShinkansenPath(path, source []int, g graph.Graph) (corrected []int, before []int, found bool, err error) {
	currentPath := append([]int(nil), path...)
	before = append([]int(nil), path...)

	for _, c := range p.correctors {
		if traced, ok := c.(preShinkansenPathCorrector); ok {
			var childBefore []int
			var childFound bool
			currentPath, childBefore, childFound, err = traced.correctWithPreShinkansenPath(currentPath, source, g)
			if err != nil {
				return nil, nil, false, err
			}
			if childFound && !found {
				before = append([]int(nil), childBefore...)
				found = true
			}
			continue
		}

		if _, ok := c.(*ShinkansenOverlapCorrector); ok && !found {
			before = append([]int(nil), currentPath...)
			found = true
		}
		currentPath, err = correctWithSourcePath(c, currentPath, source, g)
		if err != nil {
			return nil, nil, false, err
		}
	}

	return currentPath, before, found, nil
}

// 第70条補正では、新幹線の在来線展開前の要求区間も検証する。
func correctWithSourcePath(c PathCorrector, path, source []int, g graph.Graph) ([]int, error) {
	if sourceAware, ok := c.(interface {
		correctWithSource(path, source []int, g graph.Graph) ([]int, error)
	}); ok {
		return sourceAware.correctWithSource(path, source, g)
	}
	return c.Correct(path, g)
}

// CorrectWithPreShinkansenPath は経路補正結果と、新幹線展開直前の経路を返します。
func (p *PipelineCorrector) CorrectWithPreShinkansenPath(path []int, g graph.Graph) ([]int, []int, error) {
	corrected, before, _, err := p.correctWithPreShinkansenPath(path, path, g)
	return corrected, before, err
}

// --- SpecificSectionCorrector ---

type specificSectionRule struct {
	from, to                []string
	validBefore, validAfter []string
	// 第157条の在来線で、下車時に区間変更を要しないもの。第53号は基準規程第148条第1項で前途無効。
	allowDestinationExtension bool
	// 分割候補も選択乗車の経路に置き換える規則に限り、from の各辺の路線を指定する。
	splitLines []string
}

// 補正器は年版やリクエストをまたいで使われる。駅IDの対応が同じ場合に限り、
// 構築済みの読み取り専用の索引を使う。駅名だけの照合では絞り込まない。
type ruleStartIndex struct {
	mapper *graph.StationNameIDMapper
	starts []bool
}

func ruleStarts[V any](cache *atomic.Pointer[ruleStartIndex], g graph.Graph, rules map[string]V) []bool {
	railway, ok := g.(*graph.RailwayGraph)
	if !ok {
		return nil
	}
	mapper := railway.StationNameIDMapper
	if idx := cache.Load(); idx != nil && idx.mapper == mapper && len(idx.starts) == railway.NumStations() {
		return idx.starts
	}
	starts := make([]bool, railway.NumStations())
	for name := range rules {
		if id, ok := railway.GetID(name); ok {
			starts[id] = true
		}
	}
	cache.Store(&ruleStartIndex{mapper: mapper, starts: starts})
	return starts
}

type SpecificSectionCorrector struct {
	startIndex atomic.Pointer[ruleStartIndex]
	// 特定区間の一致判定に限り新幹線の対応する駅列を参照する。
	projectShinkansen bool
	overlap           *ShinkansenOverlapCorrector
	// From -> To の置換ルール (駅名の配列)
	rules     []specificSectionRule
	indexOnce sync.Once
	byStart   map[string][]int
}

func NewRule69Corrector() *SpecificSectionCorrector {
	return newRule69Corrector(NewShinkansenOverlapCorrector())
}

func newRule69Corrector(overlap *ShinkansenOverlapCorrector) *SpecificSectionCorrector {
	return &SpecificSectionCorrector{
		projectShinkansen: true,
		overlap:           overlap,
		rules: []specificSectionRule{
			// 旅客営業規則 第69条 特定区間における旅客運賃・料金計算の営業キロ又は運賃計算キロ
			{
				// （1）大沼以遠（新函館北斗方面）の各駅と、森以遠（石倉方面）の各駅との相互間
				from:        []string{"大沼", "鹿部", "渡島沼尻", "渡島砂原", "掛澗", "尾白内", "東森", "森"},
				to:          []string{"大沼", "大沼公園", "赤井川", "駒ケ岳", "森"},
				validBefore: []string{"新函館北斗"},
				validAfter:  []string{"石倉"},
			},
			{
				// （2）日暮里以遠（鶯谷又は三河島方面）の各駅と、赤羽以遠（川口、北赤羽又は十条方面）の各駅との相互間
				from:        []string{"日暮里", "尾久", "赤羽"},
				to:          []string{"日暮里", "西日暮里", "田端", "上中里", "王子", "東十条", "赤羽"},
				validBefore: []string{"鶯谷", "三河島"},
				validAfter:  []string{"川口", "北赤羽", "十条"},
			},
			{
				// （3）赤羽以遠（尾久、東十条又は十条方面）の各駅と、大宮以遠（土呂、宮原又は日進方面）の各駅との相互間
				from:        []string{"赤羽", "北赤羽", "浮間舟渡", "戸田公園", "（北）戸田", "北戸田", "武蔵浦和", "中浦和", "南与野", "与野本町", "北与野", "大宮"},
				to:          []string{"赤羽", "川口", "西川口", "蕨", "南浦和", "浦和", "北浦和", "与野", "さいたま新都心", "大宮"},
				validBefore: []string{"尾久", "東十条", "十条"},
				validAfter:  []string{"土呂", "宮原", "（川）日進"},
			},
			{
				// （4）品川以遠（東京、高輪ゲートウェイ又は大崎方面）の各駅と、鶴見以遠（新子安、国道又は羽沢横浜国大方面）の各駅との相互間
				from:        []string{"品川", "西大井", "武蔵小杉", "新川崎", "鶴見"},
				to:          []string{"品川", "大井町", "大森", "蒲田", "川崎", "鶴見"},
				validBefore: []string{"東京", "高輪ゲートウェイ", "大崎"},
				validAfter:  []string{"新子安", "国道", "羽沢横浜国大"},
			},
			{
				// （5）東京以遠（品川、有楽町又は神田方面）の各駅と、蘇我以遠（鎌取又は浜野方面）の各駅との相互間
				from:        []string{"東京", "八丁堀", "越中島", "潮見", "新木場", "葛西臨海公園", "舞浜", "新浦安", "市川塩浜", "二俣新町", "南船橋", "新習志野", "幕張豊砂", "海浜幕張", "検見川浜", "稲毛海岸", "千葉みなと", "蘇我"},
				to:          []string{"東京", "新日本橋", "馬喰町", "錦糸町", "亀戸", "平井", "新小岩", "小岩", "市川", "本八幡", "下総中山", "西船橋", "船橋", "東船橋", "津田沼", "幕張本郷", "幕張", "新検見川", "稲毛", "西千葉", "千葉", "本千葉", "蘇我"},
				validBefore: []string{"品川", "有楽町", "神田"},
				validAfter:  []string{"蘇我", "鎌取", "浜野"},
			},
			{
				// （6）山科以遠（京都方面）の各駅と、近江塩津以遠（新疋田方面）の各駅との相互間
				from:        []string{"山科", "大津", "膳所", "石山", "（東）瀬田", "南草津", "草津", "栗東", "守山", "野洲", "篠原", "近江八幡", "安土", "能登川", "稲枝", "河瀬", "南彦根", "彦根", "米原", "坂田", "田村", "長浜", "虎姫", "河毛", "高月", "木ノ本", "余呉", "近江塩津"},
				to:          []string{"山科", "大津京", "唐崎", "比叡山坂本", "おごと温泉", "堅田", "（湖）小野", "和邇", "蓬莱", "志賀", "比良", "近江舞子", "北小松", "近江高島", "安曇川", "新旭", "近江今津", "近江中庄", "マキノ", "永原", "近江塩津"},
				validBefore: []string{"京都"},
				validAfter:  []string{"新疋田"},
			},
			{
				// （7）大阪以遠（塚本又は新大阪方面）の各駅と、天王寺以遠（東部市場前又は美章園方面）の各駅との相互間
				from:        []string{"大阪", "（環）福島", "野田", "西九条", "弁天町", "大正", "芦原橋", "今宮", "新今宮", "天王寺"},
				to:          []string{"大阪", "天満", "桜ノ宮", "京橋", "大阪城公園", "森ノ宮", "玉造", "鶴橋", "桃谷", "寺田町", "天王寺"},
				validBefore: []string{"塚本", "新大阪"},
				validAfter:  []string{"東部市場前", "美章園"},
			},
			{
				// （8）三原以遠（糸崎方面）の各駅と、海田市以遠（向洋方面）の各駅との相互間
				from:        []string{"三原", "須波", "安芸幸崎", "忠海", "安芸長浜", "大乗", "竹原", "吉名", "安芸津", "風早", "安浦", "安登", "安芸川尻", "仁方", "広", "新広", "安芸阿賀", "呉", "川原石", "吉浦", "かるが浜", "天応", "呉ポートピア", "小屋浦", "水尻", "坂", "矢野", "海田市"},
				to:          []string{"三原", "本郷", "河内", "（陽）入野", "白市", "西高屋", "（陽）西条", "寺家", "八本松", "瀬野", "中野東", "安芸中野", "海田市"},
				validBefore: []string{"糸崎"},
				validAfter:  []string{"向洋"},
			},
			{
				// （9）岩国以遠（和木方面）の各駅と、櫛ケ浜以遠（徳山方面）の各駅との相互間
				from:        []string{"岩国", "南岩国", "藤生", "通津", "由宇", "（陽）神代", "大畠", "柳井港", "柳井", "田布施", "岩田", "（陽）島田", "光", "（陽）下松", "櫛ケ浜"},
				to:          []string{"岩国", "西岩国", "川西", "柱野", "欽明路", "玖珂", "周防高森", "米川", "高水", "勝間", "大河内", "周防久保", "生野屋", "周防花岡", "櫛ケ浜"},
				validBefore: []string{"和木"},
				validAfter:  []string{"徳山"},
			},
		},
	}
}

func NewRule157Corrector() *SpecificSectionCorrector {
	return &SpecificSectionCorrector{
		rules: []specificSectionRule{
			// 旅客営業規則 第157条 選択乗車
			{
				// （19）辰野以遠（宮木方面）の各駅と塩尻以遠（洗馬又は広丘方面）の各駅との相互間（小野経由、岡谷経由）
				from:        []string{"辰野", "川岸", "岡谷", "みどり湖", "塩尻"},
				to:          []string{"辰野", "信濃川島", "（中）小野", "塩尻"},
				validBefore: []string{"宮木"},
				validAfter:  []string{"洗馬", "広丘"},
			},
			{
				// （26）大阪以遠（天満又は福島方面）の各駅と、西明石以遠（大久保方面）の各駅との相互間（東海道本線及び山陽本線経由、新幹線経由）
				from:        []string{"大阪", "新大阪", "新神戸", "西明石"},
				to:          []string{"大阪", "塚本", "尼崎", "立花", "甲子園口", "西宮", "さくら夙川", "芦屋", "甲南山手", "摂津本山", "（東）住吉", "六甲道", "摩耶", "灘", "三ノ宮", "元町", "神戸", "兵庫", "新長田", "鷹取", "須磨海浜公園", "須磨", "塩屋", "垂水", "舞子", "朝霧", "明石", "西明石"},
				validBefore: []string{"天満", "（環）福島"},
				validAfter:  []string{"（陽）大久保", "姫路"},
				splitLines:  []string{"トウカ", "シンカ", "シンカ"},
			},
			{
				// （30）相生以遠（竜野方面）の各駅と東岡山以遠（高島方面）の各駅との相互間（山陽本線経由、赤穂線経由）
				allowDestinationExtension: true,
				from:                      []string{"相生", "西相生", "坂越", "播州赤穂", "天和", "備前福河", "寒河", "日生", "伊里", "備前片上", "西片上", "伊部", "香登", "長船", "邑久", "大富", "西大寺", "大多羅", "東岡山"},
				to:                        []string{"相生", "有年", "上郡", "三石", "吉永", "和気", "熊山", "万富", "瀬戸", "（陽）上道", "東岡山"},
				validBefore:               []string{"竜野"},
				validAfter:                []string{"高島"},
			},
			{
				// （31）向井原以遠（伊予市方面）の各駅と伊予大洲以遠（西大洲方面）の各駅との相互間（伊予長浜経由、内子経由）
				allowDestinationExtension: true,
				from:                      []string{"向井原", "高野川", "伊予上灘", "下灘", "串", "喜多灘", "伊予長浜", "伊予出石", "伊予白滝", "八多喜", "春賀", "五郎", "伊予大洲"},
				to:                        []string{"向井原", "伊予大平", "伊予中山", "伊予立川", "内子", "五十崎", "喜多山", "新谷", "伊予大洲"},
				validBefore:               []string{"伊予市"},
				validAfter:                []string{"西大洲"},
			},
			{
				// （41）居能以遠（宇部新川方面）の各駅と、小野田以遠（厚狭方面）の各駅との相互間（宇部線及び山陽本線経由、小野田線経由）
				allowDestinationExtension: true,
				from:                      []string{"居能", "妻崎", "長門長沢", "雀田", "小野田港", "南小野田", "南中川", "目出", "小野田"},
				to:                        []string{"居能", "岩鼻", "宇部", "小野田"},
				validBefore:               []string{"宇部新川"},
				validAfter:                []string{"厚狭"},
			},
			{
				// （42）新山口以遠（四辻又は周防下郷方面）の各駅と、宇部以遠（小野田方面）の各駅との相互間（山陽本線経由、宇部線経由）
				allowDestinationExtension: true,
				from:                      []string{"新山口", "上嘉川", "深溝", "周防佐山", "岩倉", "阿知須", "岐波", "丸尾", "床波", "常盤", "草江", "宇部岬", "東新川", "琴芝", "宇部新川", "居能", "岩鼻", "宇部"},
				to:                        []string{"新山口", "嘉川", "本由良", "厚東", "宇部"},
				validBefore:               []string{"四辻", "周防下郷"},
				validAfter:                []string{"小野田"},
			},
			{
				// （52）喜々津以遠（西諫早方面）の各駅と、浦上又は長崎駅との相互間（現川経由、本川内経由）
				allowDestinationExtension: true,
				from:                      []string{"喜々津", "東園", "大草", "本川内", "長与", "（長）高田", "道ノ尾", "西浦上", "浦上"},
				to:                        []string{"喜々津", "市布", "肥前古賀", "現川", "浦上"},
				validBefore:               []string{"西諫早"},
				validAfter:                []string{"長崎"},
			},
			{
				// （53）喜々津以遠（西諫早方面）の各駅と、長与駅との相互間（現川経由、本川内経由）
				allowDestinationExtension: true,
				from:                      []string{"喜々津", "市布", "肥前古賀", "現川", "浦上", "西浦上", "道ノ尾", "（長）高田", "長与"},
				to:                        []string{"喜々津", "東園", "大草", "本川内", "長与"},
				validBefore:               []string{"西諫早"},
				validAfter:                []string{},
			},
			{
				// （53）喜々津以遠（西諫早方面）の各駅と、高田駅との相互間（現川経由、本川内経由）
				allowDestinationExtension: true,
				from:                      []string{"喜々津", "市布", "肥前古賀", "現川", "浦上", "西浦上", "道ノ尾", "（長）高田"},
				to:                        []string{"喜々津", "東園", "大草", "本川内", "長与", "（長）高田"},
				validBefore:               []string{"西諫早"},
				validAfter:                []string{},
			},
			{
				// （53）喜々津以遠（西諫早方面）の各駅と、道ノ尾駅との相互間（現川経由、本川内経由）
				allowDestinationExtension: true,
				from:                      []string{"喜々津", "市布", "肥前古賀", "現川", "浦上", "西浦上", "道ノ尾"},
				to:                        []string{"喜々津", "東園", "大草", "本川内", "長与", "（長）高田", "道ノ尾"},
				validBefore:               []string{"西諫早"},
				validAfter:                []string{},
			},
			{
				// （53）喜々津以遠（西諫早方面）の各駅と、西浦上駅との相互間（現川経由、本川内経由）
				allowDestinationExtension: true,
				from:                      []string{"喜々津", "東園", "大草", "本川内", "長与", "（長）高田", "道ノ尾", "西浦上"},
				to:                        []string{"喜々津", "市布", "肥前古賀", "現川", "浦上", "西浦上"},
				validBefore:               []string{"西諫早"},
				validAfter:                []string{},
			},
			{
				// （54）東園駅と、浦上又は長崎駅との相互間（長与経由、現川経由）
				allowDestinationExtension: true,
				from:                      []string{"東園", "喜々津", "市布", "肥前古賀", "現川", "浦上"},
				to:                        []string{"東園", "大草", "本川内", "長与", "（長）高田", "道ノ尾", "西浦上", "浦上"},
				validBefore:               []string{},
				validAfter:                []string{"長崎"},
			},
			{
				// （54）大草駅と、浦上又は長崎駅との相互間（長与経由、現川経由）
				allowDestinationExtension: true,
				from:                      []string{"大草", "東園", "喜々津", "市布", "肥前古賀", "現川", "浦上"},
				to:                        []string{"大草", "本川内", "長与", "（長）高田", "道ノ尾", "西浦上", "浦上"},
				validBefore:               []string{},
				validAfter:                []string{"長崎"},
			},
			{
				// （54）本川内駅と、浦上又は長崎駅との相互間（長与経由、現川経由）
				allowDestinationExtension: true,
				from:                      []string{"本川内", "大草", "東園", "喜々津", "市布", "肥前古賀", "現川", "浦上"},
				to:                        []string{"本川内", "長与", "（長）高田", "道ノ尾", "西浦上", "浦上"},
				validBefore:               []string{},
				validAfter:                []string{"長崎"},
			},
		},
	}
}

func NewRule43_2Corrector() *SpecificSectionCorrector {
	return &SpecificSectionCorrector{
		rules: []specificSectionRule{
			// 旅客営業取扱基準規程 第43条の2 西小倉・小倉間及び、吉塚・博多間の区間外乗車に係わる片道乗車券等の発売方の特例
			{
				from:        []string{"南小倉", "西小倉", "小倉", "博多", "吉塚", "柚須"},
				to:          []string{"南小倉", "西小倉", "吉塚", "柚須"},
				validBefore: []string{"城野"},
				validAfter:  []string{"原町"},
			},
			{
				from:        []string{"南小倉", "西小倉", "小倉", "博多"},
				to:          []string{"南小倉", "西小倉", "博多"},
				validBefore: []string{"城野"},
				// 連絡規程第31条で旅客規程第116条を準用。地下鉄への乗継は
				// JR区間の終端を博多として扱う（第43条の2の方面指定の解釈）。
				validAfter: []string{"博多南", "竹下", "姪浜"},
			},
			{
				from:        []string{"小倉", "博多", "吉塚", "柚須"},
				to:          []string{"小倉", "吉塚", "柚須"},
				validBefore: []string{"門司", "新下関"},
				validAfter:  []string{"原町"},
			},
		},
	}
}

// NewPostZoneCleanupCorrector は、特定都区市内などの適用後に発生する不要な経由駅を消去するための事後補正ルールです。
func NewPostZoneCleanupCorrector() *SpecificSectionCorrector {
	return &SpecificSectionCorrector{
		rules: []specificSectionRule{
			// 北九州市内適用後の事後補正（出口駅の西小倉を消去して新幹線計算に乗せる）
			{
				from:        []string{"北九州市内", "小倉", "西小倉"},
				to:          []string{"北九州市内", "小倉"},
				validBefore: []string{},
				validAfter:  []string{"博多", "吉塚"},
			},
		},
	}
}

// sectionMatch は判定用駅列で一致した規則と区間を表す。
type sectionMatch struct {
	index, start, end int
	reverse           bool
}

// matchingPath は規則の判定に使う駅列と元の辺への対応を返す。
func (c *SpecificSectionCorrector) matchingPath(path []int, g graph.Graph) ([]int, []int) {
	if c.projectShinkansen {
		overlap := c.overlap
		if overlap == nil {
			overlap = NewShinkansenOverlapCorrector()
		}
		return overlap.expand(path, g)
	}
	return path, nil
}

func (c *SpecificSectionCorrector) matches(names []string) []sectionMatch {
	return c.matchStations(names, nil, nil)
}

func (c *SpecificSectionCorrector) matchStations(names []string, path []int, g graph.Graph) []sectionMatch {
	return c.findStationMatches(names, path, g, false)
}

func (c *SpecificSectionCorrector) findStationMatches(names []string, path []int, g graph.Graph, shareEndpoint bool) []sectionMatch {
	// 両方向の先頭駅を登録し、同じ駅から始まる規則は定義順に試す。
	c.indexOnce.Do(func() {
		c.byStart = make(map[string][]int)
		for i, rule := range c.rules {
			if len(rule.from) == 0 {
				continue
			}
			first, last := rule.from[0], rule.from[len(rule.from)-1]
			c.byStart[first] = append(c.byStart[first], i)
			if last != first {
				c.byStart[last] = append(c.byStart[last], i)
			}
		}
	})
	starts := ruleStarts(&c.startIndex, g, c.byStart)
	n := len(names)
	if g != nil {
		n = len(path)
	}
	nameAt := func(i int) string {
		if g != nil {
			return g.GetName(path[i])
		}
		return names[i]
	}
	var matches []sectionMatch
	for i := 0; i < n; i++ {
		if starts != nil && uint(path[i]) < uint(len(starts)) && !starts[path[i]] {
			continue
		}
		for _, index := range c.byStart[nameAt(i)] {
			rule := &c.rules[index]
			if i+len(rule.from) > n {
				continue
			}
			forward, reverse := true, true
			for j, name := range rule.from {
				forward = forward && nameAt(i+j) == name
				reverse = reverse && nameAt(i+j) == rule.from[len(rule.from)-1-j]
				if !forward && !reverse {
					break
				}
			}
			if !forward && !reverse {
				continue
			}
			before, after := rule.validBefore, rule.validAfter
			if reverse && !forward {
				before, after = after, before
			}
			if i > 0 && !containsStation(before, nameAt(i-1)) || i+len(rule.from) < n && !containsStation(after, nameAt(i+len(rule.from))) {
				continue
			}
			matches = append(matches, sectionMatch{index, i, i + len(rule.from) - 1, reverse && !forward})
			i += len(rule.from) - 1
			// 分割候補では第69条第1項第2号・第3号が赤羽を共有できる。
			// 運賃補正では同じ駅を二重に置換しないよう、従来どおり次の駅に進む。
			if shareEndpoint && len(rule.from) > 1 {
				i--
			}
			break
		}
	}
	return matches
}

// matchingSections は経路表現の展開と規則の判定を共通化する。
func (c *SpecificSectionCorrector) matchingSections(path []int, g graph.Graph) ([]int, []int, []sectionMatch) {
	projected, origins := c.matchingPath(path, g)
	return projected, origins, c.matchStations(nil, projected, g)
}

func (c *SpecificSectionCorrector) Correct(path []int, g graph.Graph) ([]int, error) {
	if len(path) == 0 {
		return path, nil
	}
	projected, origins, matches := c.matchingSections(path, g)
	var edits []pathEdit
	for _, match := range matches {
		names := c.rules[match.index].to
		if match.reverse {
			names = reverseStrings(names)
		}
		var replacement []int
		for _, name := range names {
			if id, ok := g.GetID(name); ok {
				replacement = append(replacement, id)
			}
		}
		edits = append(edits, pathEdit{match.start, match.end, replacement})
	}
	return applyProjectedEdits(path, projected, origins, edits), nil
}

// --- ShinkansenOverlapCorrector ---

type ShinkansenOverlapCorrector struct {
	// 新幹線の特例区間を在来線の駅配列に展開するマッピング
	mappings     overlapMappings
	mappingIndex atomic.Pointer[ruleStartIndex]

	// 控除する重複区間のルール
	overlapDeductions [][]string
	deductionOnce     sync.Once
	deductionStarts   map[string][][]string
	deductionIndex    atomic.Pointer[ruleStartIndex]

	edition2028 bool
}

// 新幹線の乗車区間と、それに対応する在来線の駅列。どちらも両端を含む。
type overlapMapping struct {
	shinkansen, conventional []string
	// 第16条の2第2項では、逆向きの在来線区間も通しで乗ることが展開の条件。
	returnVia []string
}

// 乗車方向ごとに先頭駅で引けるようにする。
type overlapMappings map[string][]overlapMapping

func (m overlapMappings) addAdjacent(routes ...[]string) {
	for _, route := range routes {
		start, end := route[0], route[len(route)-1]
		m[start] = append(m[start], overlapMapping{shinkansen: []string{start, end}, conventional: route})
		m[end] = append(m[end], overlapMapping{shinkansen: []string{end, start}, conventional: reverseStrings(route)})
	}
}

func (m overlapMappings) addReturn(shinkansen, conventional []string) {
	start, end := shinkansen[0], shinkansen[len(shinkansen)-1]
	back := reverseStrings(conventional)
	m[start] = append(m[start], overlapMapping{shinkansen: shinkansen, conventional: conventional, returnVia: back})
	m[end] = append(m[end], overlapMapping{shinkansen: reverseStrings(shinkansen), conventional: back, returnVia: conventional})
}

// 通常の補正で使う対応表は初期化後に変更しない。
var defaultOverlapMappings = newOverlapMappings()

func NewShinkansenOverlapCorrector() *ShinkansenOverlapCorrector {
	// 控除対象となる折り返し区間の片道ルート（分岐駅 -> 折り返し駅）
	branchPaths := [][]string{
		{"羽前千歳", "北山形", "山形"},
		{"北山形", "山形"},
		{"安積永盛", "（北）郡山"},
		{"宮内", "長岡"},
		{"宝積寺", "岡本", "宇都宮"},
		{"神田", "東京"},
		{"（中）金山", "尾頭橋", "名古屋"},
		{"山科", "京都"},
		{"東岡山", "高島", "西川原", "岡山"},
		{"倉敷", "中庄", "庭瀬", "北長瀬", "岡山"},
		{"浦上", "長崎"},
		{"宇土", "富合", "川尻", "西熊本", "熊本"},
		{"日暮里", "鶯谷", "上野"},
	}

	// 片道ルートから「分岐駅 -> 折り返し駅 -> 分岐駅」の完全な往復パターンを自動生成する
	deductions := make([][]string, len(branchPaths))
	for i, bp := range branchPaths {
		deduction := make([]string, 0, len(bp)*2-1)
		deduction = append(deduction, bp...)
		for k := len(bp) - 2; k >= 0; k-- {
			deduction = append(deduction, bp[k])
		}
		deductions[i] = deduction
	}

	return &ShinkansenOverlapCorrector{
		mappings:          defaultOverlapMappings,
		overlapDeductions: deductions,
	}
}

func newOverlapMappings() overlapMappings {
	m := make(overlapMappings)
	m.addAdjacent([][]string{
		{"（北）福島", "笹木野", "庭坂", "板谷", "峠", "（奥）大沢", "関根", "米沢"},
		{"米沢", "置賜", "高畠"},
		{"高畠", "赤湯"},
		{"赤湯", "中川", "羽前中山", "かみのやま温泉"},
		{"かみのやま温泉", "茂吉記念館前", "蔵王", "山形"},
		{"山形", "北山形", "羽前千歳", "南出羽", "漆山", "高擶", "天童南", "天童"},
		{"天童", "乱川", "神町", "さくらんぼ東根"},
		{"さくらんぼ東根", "東根", "村山"},
		{"村山", "袖崎", "大石田"},
		{"大石田", "北大石田", "芦沢", "舟形", "新庄"},
		{"熱海", "函南", "三島"},
		{"静岡", "安倍川", "用宗", "焼津", "西焼津", "藤枝", "六合", "（東）島田", "金谷", "菊川", "掛川"},
		{"掛川", "愛野", "袋井", "御厨", "磐田", "豊田町", "天竜川", "浜松"},
		{"浜松", "高塚", "舞阪", "弁天島", "新居町", "鷲津", "新所原", "二川", "豊橋"},
		{"豊橋", "西小坂井", "愛知御津", "三河大塚", "三河三谷", "蒲郡", "三河塩津", "三ケ根", "幸田", "相見", "岡崎", "西岡崎", "安城", "三河安城"},
		{"三河安城", "東刈谷", "野田新町", "刈谷", "逢妻", "大府", "共和", "南大高", "大高", "笠寺", "熱田", "（中）金山", "尾頭橋", "名古屋"},
		{"米原", "彦根", "南彦根", "河瀬", "稲枝", "能登川", "安土", "近江八幡", "篠原", "野洲", "守山", "栗東", "草津", "南草津", "（東）瀬田", "石山", "膳所", "大津", "山科", "京都"},
		{"京都", "西大路", "（東）桂川", "向日町", "長岡京", "（東）山崎", "島本", "高槻", "摂津富田", "ＪＲ総持寺", "茨木", "千里丘", "岸辺", "吹田", "東淀川", "新大阪"},
		{"西明石", "（陽）大久保", "魚住", "土山", "東加古川", "加古川", "宝殿", "曽根", "ひめじ別所", "御着", "東姫路", "姫路"},
		{"姫路", "手柄山平和公園", "英賀保", "はりま勝原", "網干", "竜野", "相生"},
		{"相生", "有年", "上郡", "三石", "吉永", "和気", "熊山", "万富", "瀬戸", "（陽）上道", "東岡山", "高島", "西川原", "岡山"},
		{"岡山", "北長瀬", "庭瀬", "中庄", "倉敷", "西阿知", "新倉敷"},
		{"新倉敷", "金光", "鴨方", "里庄", "笠岡", "大門", "東福山", "福山"},
		{"徳山", "新南陽", "福川", "（陽）戸田", "富海", "防府", "大道", "四辻", "新山口"},
		{"新山口", "嘉川", "本由良", "厚東", "宇部", "小野田", "厚狭"},
		{"厚狭", "埴生", "小月", "長府", "新下関"},
		{"久留米", "荒木", "西牟田", "羽犬塚", "筑後船小屋"},
		{"熊本", "西熊本", "川尻", "富合", "宇土", "松橋", "小川", "有佐", "千丁", "新八代"},
		{"諫早", "西諫早", "喜々津", "市布", "肥前古賀", "現川", "浦上", "長崎"},
		{"東京", "神田", "秋葉原", "御徒町", "上野"},
		{"上野", "鶯谷", "日暮里", "西日暮里", "田端", "上中里", "王子", "東十条", "赤羽", "川口", "西川口", "蕨", "南浦和", "浦和", "北浦和", "与野", "さいたま新都心", "大宮"},
		{"大宮", "土呂", "東大宮", "蓮田", "白岡", "新白岡", "久喜", "東鷲宮", "栗橋", "古河", "野木", "間々田", "小山"},
		{"小山", "小金井", "自治医大", "石橋", "雀宮", "宇都宮"},
		{"宇都宮", "岡本", "宝積寺", "氏家", "蒲須坂", "片岡", "矢板", "（北）野崎", "西那須野", "那須塩原"},
		{"那須塩原", "黒磯", "高久", "黒田原", "豊原", "白坂", "新白河"},
		{"新白河", "白河", "久田野", "泉崎", "矢吹", "鏡石", "須賀川", "安積永盛", "（北）郡山"},
		{"（北）郡山", "日和田", "五百川", "本宮", "杉田", "二本松", "安達", "松川", "金谷川", "南福島", "（北）福島"},
		{"大宮", "宮原", "上尾", "北上尾", "桶川", "北本", "鴻巣", "北鴻巣", "吹上", "行田", "熊谷"},
		{"越後湯沢", "石打", "（上）大沢", "上越国際スキー場前", "塩沢", "六日町", "五日町", "浦佐"},
		{"浦佐", "八色", "小出", "越後堀之内", "北堀之内", "越後川口", "小千谷", "越後滝谷", "宮内", "長岡"},
	}...)
	return m
}

// reverseStrings は文字列配列を反転させます
func reverseStrings(s []string) []string {
	res := make([]string, len(s))
	for i := 0; i < len(s); i++ {
		res[i] = s[len(s)-1-i]
	}
	return res
}

// Correctは折り返し控除に関係する元の区間だけを在来線へ展開する。
func (c *ShinkansenOverlapCorrector) Correct(path []int, g graph.Graph) ([]int, error) {
	return c.correct(path, g, false), nil
}

// expandは元のエッジ位置を各展開後エッジに対応させる。会社情報は持たない。
func (c *ShinkansenOverlapCorrector) expand(path []int, g graph.Graph) ([]int, []int) {
	if len(path) == 0 {
		return path, nil
	}
	// 実際に展開する区間が現れたときだけ投影用の配列を作る。
	var expanded, origins []int
	starts := ruleStarts(&c.mappingIndex, g, c.mappings)
	for i := 0; i+1 < len(path); {
		var mapping *overlapMapping
		if uint(path[i]) >= uint(len(starts)) || starts[path[i]] {
			mapping = c.mappings.match(path, i, g)
		}
		if mapping == nil {
			if expanded != nil {
				expanded = append(expanded, path[i+1])
				origins = append(origins, i)
			}
			i++
			continue
		}
		if expanded == nil {
			expanded = make([]int, i+1, len(path))
			copy(expanded, path)
			origins = make([]int, i+1, len(path))
			for j := range origins {
				origins[j] = j - 1
			}
		}
		end := i + len(mapping.shinkansen) - 1
		for _, name := range mapping.conventional[1:] {
			if id, ok := g.GetID(name); ok {
				expanded = append(expanded, id)
				// 複数駅区間は全展開する重複判定専用で、元の経路への投影には使わない。
				origins = append(origins, end-1)
			}
		}
		i = end
	}
	if expanded == nil {
		return path, nil
	}
	return expanded, origins
}

func (m overlapMappings) match(path []int, start int, g graph.Graph) *overlapMapping {
	candidates := m[g.GetName(path[start])]
	for i := range candidates {
		rule := &candidates[i]
		if !matchesStations(path, start, rule.shinkansen, g) {
			continue
		}
		// 在来線が先なら新幹線の乗車駅で、後なら降車駅で折り返す。
		if back := rule.returnVia; back != nil {
			before := start - len(back) + 1
			after := start + len(rule.shinkansen) - 1
			if !matchesStations(path, before, back, g) && !matchesStations(path, after, back, g) {
				continue
			}
		}
		return rule
	}
	return nil
}

func matchesStations(path []int, start int, names []string, g graph.Graph) bool {
	if start < 0 || start+len(names) > len(path) {
		return false
	}
	for i, name := range names {
		if g.GetName(path[start+i]) != name {
			return false
		}
	}
	return true
}

type overlapSpan struct{ start, end int }

// deductionSpansは従来と同じ条件・優先順で成立した折り返し位置を返す。
func (c *ShinkansenOverlapCorrector) deductionSpans(path []int, g graph.Graph) []overlapSpan {
	c.deductionOnce.Do(func() {
		c.deductionStarts = make(map[string][][]string)
		for _, deduction := range c.overlapDeductions {
			if len(deduction) >= 3 {
				c.deductionStarts[deduction[0]] = append(c.deductionStarts[deduction[0]], deduction)
			}
		}
	})
	starts := ruleStarts(&c.deductionIndex, g, c.deductionStarts)
	var spans []overlapSpan
	for i := 1; i+3 < len(path); {
		if uint(path[i]) < uint(len(starts)) && !starts[path[i]] {
			i++
			continue
		}
		matched := false
		for _, deduction := range c.deductionStarts[g.GetName(path[i])] {
			end := i + len(deduction) - 1
			if end+1 >= len(path) {
				continue
			}
			if !matchesStations(path, i, deduction, g) {
				continue
			}
			before, after := g.GetName(path[i-1]), g.GetName(path[end+1])
			if before == deduction[1] || after == deduction[len(deduction)-2] || before == after {
				continue
			}
			spans = append(spans, overlapSpan{i, end})
			i = end + 1
			matched = true
			break
		}
		if !matched {
			i++
		}
	}
	return spans
}

func (c *ShinkansenOverlapCorrector) correct(path []int, g graph.Graph, expandAll bool) []int {
	expanded, origins := c.expand(path, g)
	if len(expanded) == 0 {
		return expanded
	}
	spans := c.deductionSpans(expanded, g)
	if !expandAll && len(spans) == 0 {
		return append([]int(nil), path...)
	}
	var edits []pathEdit
	for _, span := range spans {
		edits = append(edits, pathEdit{span.start, span.end, []int{expanded[span.start]}})
	}
	if expandAll {
		// 検証・在来線券採用では全区間を明示的に保持する。
		return applyProjectedEdits(expanded, expanded, nil, edits)
	}
	return applyProjectedEdits(path, expanded, origins, edits)
}

// 全展開は重複検証、または実際に在来線の券を採用する処理だけが使う。
type conventionalPathCorrector struct{ *ShinkansenOverlapCorrector }

func (c *conventionalPathCorrector) Correct(path []int, g graph.Graph) ([]int, error) {
	return c.correct(path, g, true), nil
}

func (c *conventionalPathCorrector) correctWithPreShinkansenPath(path, source []int, g graph.Graph) ([]int, []int, bool, error) {
	corrected, err := c.Correct(path, g)
	return corrected, append([]int(nil), path...), true, err
}

// 経路自動検索で使う在来線券候補の補正。経路入力には使用しない。
func automaticSplitCorrector(c PathCorrector) PathCorrector {
	switch v := c.(type) {
	case *PipelineCorrector:
		children := make([]PathCorrector, len(v.correctors))
		for i, child := range v.correctors {
			children[i] = automaticSplitCorrector(child)
		}
		return NewPipelineCorrector(children...)
	case *ShinkansenOverlapCorrector:
		return &conventionalPathCorrector{v}
	default:
		return c
	}
}

// 補正禁止モードでも適用する二つの特例。
func newUncorrectPathCorrectorFrom(corrector PathCorrector) PathCorrector {
	overlap := overlapFromCorrector(corrector)
	if overlap == nil {
		overlap = NewShinkansenOverlapCorrector()
	}
	return NewPipelineCorrector(overlap, NewRule43_2Corrector())
}

func overlapFromCorrector(c PathCorrector) *ShinkansenOverlapCorrector {
	switch v := c.(type) {
	case *PipelineCorrector:
		for _, child := range v.correctors {
			if overlap := overlapFromCorrector(child); overlap != nil {
				return overlap
			}
		}
	case *ShinkansenOverlapCorrector:
		return v
	case *conventionalPathCorrector:
		return v.ShinkansenOverlapCorrector
	case *SpecificSectionCorrector:
		return v.overlap
	case *Article70Corrector:
		return v.overlap
	}
	return nil
}

// CorrectPathForMode はモードに応じて経路補正パイプラインを選択します。
// 通常・最安では指定された全補正を適用し、補正禁止では上記二つの特例だけを適用します。
// 特定都区市内・東京山手線内・大阪新大阪特例などの運賃特例は、その後SpecialFareRuleResolverがモードごとの順序で適用します。
func CorrectPathForMode(path []int, g graph.Graph, corrector PathCorrector, mode string) ([]int, error) {
	if mode == "uncorrect" {
		return newUncorrectPathCorrectorFrom(corrector).Correct(path, g)
	}
	return corrector.Correct(path, g)
}

// correctPathForModeWithPreShinkansenPath は、一般的な経路補正結果と
// 大都市近郊区間判定に使う新幹線展開直前の経路を返します。
func correctPathForModeWithPreShinkansenPath(path []int, g graph.Graph, corrector PathCorrector, mode string) (corrected []int, before []int, err error) {
	if mode == "uncorrect" {
		corrected, err = newUncorrectPathCorrectorFrom(corrector).Correct(path, g)
		return corrected, append([]int(nil), path...), err
	}

	if traced, ok := corrector.(preShinkansenPathCorrector); ok {
		corrected, before, _, err = traced.correctWithPreShinkansenPath(path, path, g)
		return corrected, before, err
	}

	corrected, err = corrector.Correct(path, g)
	if err != nil {
		return nil, nil, err
	}
	// 新幹線展開位置を追跡できないCorrectorでは、入力経路を
	// 展開前の経路として扱います。
	return corrected, append([]int(nil), path...), nil
}

// CorrectPathForModeWithRouteExtensions は、対応表に一致する最安モードの
// 経路をnormalモードの運賃評価へ渡すための経路と評価モードを返します。
// 最安候補の運賃比較が必要な呼び出し元は、
// SelectCheapestPathWithRouteExtensionsを使用します。
func CorrectPathForModeWithRouteExtensions(path []int, g graph.Graph, corrector PathCorrector, extensions *RouteExtensionMatcher, mode string) ([]int, string, error) {
	corrected, evaluationMode, _, err := CorrectPathForModeWithRouteExtensionsAndPreShinkansenPath(path, g, corrector, extensions, mode)
	return corrected, evaluationMode, err
}

// CorrectPathForModeWithRouteExtensionsAndPreShinkansenPath は、対応表に一致する
// 最安モードの経路、運賃評価モード、新幹線展開直前の判定経路を返します。
func CorrectPathForModeWithRouteExtensionsAndPreShinkansenPath(path []int, g graph.Graph, corrector PathCorrector, extensions *RouteExtensionMatcher, mode string) ([]int, string, []int, error) {
	allowExtension := mode == "cheapest" && extensions != nil && !IsSuburbanAreaComplete(path, g)
	corrected, before, err := correctPathForModeWithPreShinkansenPath(path, g, corrector, mode)
	if err != nil {
		return nil, NormalizeFareEvaluationMode(mode), nil, err
	}
	if allowExtension {
		if extended, ok := extensions.MatchEither(corrected); ok {
			return extended, "normal", append([]int(nil), extended...), nil
		}
	}
	return corrected, NormalizeFareEvaluationMode(mode), before, nil
}
