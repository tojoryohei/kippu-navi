package usecase

import "math"

// 年版・グラフ・乗客・割引が固定された1回の分割計算だけで共有する。
// 分割位置で変わる利用区間の包含判定や同額時の優先順位は保存しない。
type extensionEvaluationCache struct {
	sets []extensionEvaluationSet
}

const maxExtensionEvaluations = 8_192

type extensionEvaluationSet struct {
	entries [2]extensionEvaluation
	recent  int
}

type extensionEvaluation struct {
	path, chosen        cachedStations
	evaluated, eligible bool
	amount              int
}

// ハッシュは格納先を選ぶためだけに使い、ヒット時は必ず全駅を照合する。
func pricingPathHash(path []int) uint32 {
	h := uint32(2166136261)
	for _, id := range path {
		h = (h ^ uint32(id)) * 16777619
	}
	return h
}

// 同じ発着でも経由により第70条などの適用が変わる。衝突時は同じ組の
// 2件を照合し、どちらにも一致しなければ古い方を次の格納先にする。
func (c *extensionEvaluationCache) set(path []int) *extensionEvaluationSet {
	if c.sets == nil {
		c.sets = make([]extensionEvaluationSet, maxExtensionEvaluations/2)
	}
	return &c.sets[pricingPathHash(path)%(maxExtensionEvaluations/2)]
}

func (c *extensionEvaluationCache) lookup(path []int) (*extensionEvaluation, bool) {
	set := c.set(path)
	for i := range set.entries {
		e := &set.entries[i]
		if len(e.chosen) > 0 && e.path.equal(path) {
			set.recent = i
			return e, true
		}
	}
	return nil, false
}

// 近郊区間の補正が成功しても、今回の利用区間を含まない場合は駅列だけを保存する。
// その場合、評価額まで確定済みの経路は追い出さない。
// 退避していた駅列の領域を次回の仮置きに使う。
func (c *extensionEvaluationCache) store(path []int, pending *extensionEvaluation) *extensionEvaluation {
	set := c.set(path)
	index := set.recent ^ 1
	if !pending.evaluated && set.entries[index].evaluated {
		index = set.recent
		if set.entries[index].evaluated {
			return nil
		}
	}
	set.recent = index
	slot := &set.entries[index]
	pending.path = slot.path.store(path)
	prev := slot.chosen
	*slot = *pending
	*pending = extensionEvaluation{chosen: prev[:0]}
	return slot
}

// 補正後の通常運賃は同じリクエスト内だけで共有する。金額だけの候補比較と違い、
// 割引条件や券面の復元には会社別距離、最終経路、連絡運賃の情報も必要になる。
const maxSegmentCalculations = 512

type segmentCalculationSet struct {
	entries [2]segmentCalculation
	recent  int
}

type segmentCalculation struct {
	path   cachedStations
	result *CalculationResult
}

func (c *RouteTicketCalculator) evaluateSegment(path []int, mode string, single SingleStationOptions) (*CalculationResult, []int, error) {
	cache := c.pricingSearch
	if cache == nil || mode != "normal" || single != (SingleStationOptions{}) {
		return c.evaluator.ExecuteWithOptions(path, mode, single)
	}
	if cache.segments == nil {
		// 単独計算では候補比較直後の再利用が主なので1組で足りる。
		sets := 1
		if cache.evaluations != nil {
			sets = maxSegmentCalculations / 2
		}
		cache.segments = make([]segmentCalculationSet, sets)
	}
	set := &cache.segments[pricingPathHash(path)%uint32(len(cache.segments))]
	for i := range set.entries {
		slot := &set.entries[i]
		if slot.result != nil && slot.path.equal(path) {
			set.recent = i
			return slot.result, slot.result.FinalPath, nil
		}
	}
	res, transformed, err := c.evaluator.ExecuteWithOptions(path, mode, single)
	if err == nil && res != nil {
		// ExecuteWithOptions が返す変換後の経路は res.FinalPath。割引適用時は
		// price がコピーを作るので、無割引の計算結果を保持できる。
		set.recent ^= 1
		slot := &set.entries[set.recent]
		slot.path = slot.path.store(path)
		slot.result = res
	}
	return res, transformed, err
}

// 駅IDが収まらない場合はキャッシュを使わず通常どおり評価する。
type cachedStations []uint16

func (p cachedStations) store(path []int) cachedStations {
	if cap(p) < len(path) {
		p = make(cachedStations, len(path))
	}
	p = p[:len(path)]
	for i, id := range path {
		if uint(id) > math.MaxUint16 {
			return nil
		}
		p[i] = uint16(id)
	}
	return p
}

func (p cachedStations) equal(path []int) bool {
	if len(p) != len(path) {
		return false
	}
	for i, id := range path {
		if int(p[i]) != id {
			return false
		}
	}
	return true
}

func (p cachedStations) contains(input []int) bool {
	for i := 0; i+len(input) <= len(p); i++ {
		if p[i : i+len(input)].equal(input) {
			return true
		}
	}
	return false
}

func (p cachedStations) stations() []int {
	ids := make([]int, len(p))
	for i, id := range p {
		ids[i] = int(id)
	}
	return ids
}
