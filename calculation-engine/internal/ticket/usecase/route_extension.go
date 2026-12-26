package usecase

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
	"errors"
	"fmt"
	"slices"
	"strconv"
)

// 延長区間の営業キロは、私鉄区間も含めて60km以下とする。
const maxRouteExtensionEigyoKilo domain.DeciKilo = 600

// RouteExtensionFareEvaluator は物理経路を運賃評価する関数です。
// 最安モードの候補比較では、呼び出し側がnormalモードを指定します。
type RouteExtensionFareEvaluator func(path []int) (int, error)

// RouteExtensionMatcher は入力経路と延長経路の対応表を検索します。
// 経路全体をキーにしたmapを使いますが、ハッシュ値だけは信頼せず、
// 検索時に保存済みの入力経路とも完全一致を確認します。
type RouteExtensionMatcher struct {
	entries     map[string]routeExtensionEntry
	maxInputLen int
}

type routeExtensionEntry struct {
	inputPath  []int
	outputPath []int
}

// NewRouteExtensionMatcher は駅名で定義された対応表を駅IDへ解決します。
// 対応表に含まれる経路は、仮想エッジを含まない物理エッジで構成されている必要があります。
func NewRouteExtensionMatcher(rules []ticketdomain.RouteExtension, g graph.Graph) (*RouteExtensionMatcher, error) {
	if g == nil {
		return nil, errors.New("経路延長対応表のグラフがnilです")
	}

	idRules := make([]ticketdomain.RouteExtensionIDs, 0, len(rules))
	for i, rule := range rules {
		input, err := resolveExtensionPath(rule.InputPath, g)
		if err != nil {
			return nil, fmt.Errorf("経路延長対応表[%d]の入力経路: %w", i, err)
		}
		output, err := resolveExtensionPath(rule.OutputPath, g)
		if err != nil {
			return nil, fmt.Errorf("経路延長対応表[%d]の出力経路: %w", i, err)
		}
		idRules = append(idRules, ticketdomain.RouteExtensionIDs{
			InputPath:  toInt32Path(input),
			OutputPath: toInt32Path(output),
		})
	}
	return newRouteExtensionMatcher(idRules, g)
}

// NewRouteExtensionMatcherIDs は、駅IDで生成された対応表からMatcherを作成します。
// WASMではこの形式を使い、駅名JSONを実行時に解析しません。
func NewRouteExtensionMatcherIDs(rules []ticketdomain.RouteExtensionIDs, g graph.Graph) (*RouteExtensionMatcher, error) {
	if g == nil {
		return nil, errors.New("経路延長対応表のグラフがnilです")
	}
	return newRouteExtensionMatcher(rules, g)
}

func newRouteExtensionMatcher(rules []ticketdomain.RouteExtensionIDs, g graph.Graph) (*RouteExtensionMatcher, error) {
	matcher := &RouteExtensionMatcher{entries: make(map[string]routeExtensionEntry, len(rules))}
	physical := physicalGraphForExtensions(g)
	for i, rule := range rules {
		input := int32PathToInt(rule.InputPath)
		output := int32PathToInt(rule.OutputPath)
		if len(input) < 2 || len(output) <= len(input) || !slices.Equal(output[:len(input)], input) {
			return nil, fmt.Errorf("経路延長対応表[%d]の出力経路が入力経路の延長ではありません", i)
		}
		if domain.HasDuplicateStation(input) || domain.HasDuplicateStation(output) {
			return nil, fmt.Errorf("経路延長対応表[%d]に駅の重複があります", i)
		}
		if err := validatePhysicalPath(physical, input); err != nil {
			return nil, fmt.Errorf("経路延長対応表[%d]の入力経路: %w", i, err)
		}
		if err := validatePhysicalPath(physical, output); err != nil {
			return nil, fmt.Errorf("経路延長対応表[%d]の出力経路: %w", i, err)
		}

		matcher.maxInputLen = max(matcher.maxInputLen, len(input))
		key := extensionPathKey(input)
		if _, exists := matcher.entries[key]; exists {
			return nil, fmt.Errorf("経路延長対応表[%d]で入力経路が重複しています", i)
		}
		matcher.entries[key] = routeExtensionEntry{
			inputPath:  append([]int(nil), input...),
			outputPath: append([]int(nil), output...),
		}
	}
	return matcher, nil
}

func toInt32Path(path []int) []int32 {
	out := make([]int32, len(path))
	for i, id := range path {
		out[i] = int32(id)
	}
	return out
}

func int32PathToInt(path []int32) []int {
	out := make([]int, len(path))
	for i, id := range path {
		out[i] = int(id)
	}
	return out
}

func resolveExtensionPath(names []string, g graph.Graph) ([]int, error) {
	if len(names) == 0 {
		return nil, errors.New("経路が空です")
	}
	path := make([]int, len(names))
	for i, name := range names {
		id, ok := g.GetID(name)
		if !ok {
			return nil, fmt.Errorf("駅が見つかりません: %s", name)
		}
		path[i] = id
	}
	return path, nil
}

func physicalGraphForExtensions(g graph.Graph) graph.Graph {
	if railway, ok := g.(*graph.RailwayGraph); ok {
		if railway.PhysicalEdgeCounts != nil {
			return graph.NewPhysicalGraphView(railway)
		}
	}
	return g
}

func validatePhysicalPath(g graph.TopologyProvider, path []int) error {
	for i := 0; i+1 < len(path); i++ {
		found := false
		for _, edge := range g.GetEdges(path[i]) {
			if edge.ToID == path[i+1] {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("物理エッジが見つかりません: %d -> %d", path[i], path[i+1])
		}
	}
	return nil
}

// Match は入力経路に完全一致する延長経路を返します。
func (m *RouteExtensionMatcher) Match(path []int) ([]int, bool) {
	if m == nil || len(path) == 0 {
		return nil, false
	}
	entry, ok := m.entries[extensionPathKey(path)]
	if !ok || !slices.Equal(entry.inputPath, path) {
		return nil, false
	}
	return append([]int(nil), entry.outputPath...), true
}

// MatchEither は入力経路の正方向または逆方向に一致する延長経路を返します。
// 対応表は片方向だけ保持し、逆方向に一致した場合は出力経路を反転します。
func (m *RouteExtensionMatcher) MatchEither(path []int) ([]int, bool) {
	// 長い経路は駅列を文字列化・反転する前に登録の有無が分かる。
	if m == nil || len(path) > m.maxInputLen {
		return nil, false
	}
	if extended, ok := m.Match(path); ok {
		return extended, true
	}
	if len(path) == 0 {
		return nil, false
	}
	reversed := append([]int(nil), path...)
	slices.Reverse(reversed)
	entry, ok := m.entries[extensionPathKey(reversed)]
	if !ok || !slices.Equal(entry.inputPath, reversed) {
		return nil, false
	}
	output := append([]int(nil), entry.outputPath...)
	slices.Reverse(output)
	return output, true
}

type extensionDirection uint8

const (
	extendOrigin extensionDirection = iota
	extendDestination
)

type extensionSearchSpec struct {
	direction extensionDirection
	zone      ticketdomain.SpecialZone
}

type extensionSearchState struct {
	path           []int
	addedEigyoKilo domain.DeciKilo
}

// SelectCheapestPathWithRouteExtensions は、最安モードの物理経路候補を
// normalで評価し、最安の経路を返します。対応表に一致した場合は
// 運賃比較を行わず、対応表の出力経路を採用します。
func SelectCheapestPathWithRouteExtensions(
	path []int,
	g graph.Graph,
	corrector PathCorrector,
	extensions *RouteExtensionMatcher,
	zones *graphio.SpecialZoneRegistry,
	fareEval RouteExtensionFareEvaluator,
) ([]int, error) {
	selected, _, err := SelectCheapestPathWithRouteExtensionsAndPreShinkansenPath(path, g, corrector, extensions, zones, fareEval)
	return selected, err
}

// SelectCheapestPathWithRouteExtensionsAndPreShinkansenPath は、最安モードの
// 採用経路と、大都市近郊区間判定に使う新幹線展開直前の経路を返します。
func SelectCheapestPathWithRouteExtensionsAndPreShinkansenPath(
	path []int,
	g graph.Graph,
	corrector PathCorrector,
	extensions *RouteExtensionMatcher,
	zones *graphio.SpecialZoneRegistry,
	fareEval RouteExtensionFareEvaluator,
) ([]int, []int, error) {
	if len(path) < 2 {
		return nil, nil, domain.ErrInvalidPath
	}
	if IsSuburbanAreaComplete(path, g) {
		if corrector == nil {
			corrector = NewSuburbanAreaCorrector(fareEval)
		}
		return correctPathForModeWithPreShinkansenPath(path, g, corrector, "normal")
	}

	// 都市延長には通常補正後の経路、第69条の延長には元の乗車経路を使う。
	input := path
	before := append([]int(nil), path...)
	if corrector != nil {
		var err error
		path, before, err = correctPathForModeWithPreShinkansenPath(path, g, corrector, "normal")
		if err != nil {
			return nil, nil, err
		}
	}
	if fareEval == nil {
		return path, before, nil
	}

	candidates := make([][]int, 0, 8)
	addCandidate := func(candidate []int) {
		if len(candidate) < 2 || containsPath(candidates, candidate) || hasDuplicateTicketStation(candidate, g) {
			return
		}
		candidates = append(candidates, append([]int(nil), candidate...))
	}
	addWithExtensions := func(base []int) {
		addCandidate(base)
		if extensions != nil {
			if extended, ok := extensions.MatchEither(base); ok {
				addCandidate(extended)
				return
			}
		}
		for _, extended := range sequentialRouteExtensions(base, g, zones) {
			addCandidate(extended)
		}
	}
	addWithExtensions(path)
	// 同額では既存候補を優先する。第69条・第157条の延長は補正前の乗車経路から作る。
	if corrector != nil {
		for _, extended := range specificSectionExtensionsForEdition(input, g, zones, uses2028Overlap(corrector)) {
			corrected, _, err := correctPathForModeWithPreShinkansenPath(extended, g, corrector, "normal")
			if err == nil && !hasDuplicateTicketStation(corrected, g) {
				addWithExtensions(corrected)
			}
		}
	}

	var best []int
	bestFare := 0
	for _, candidate := range candidates {
		fare, err := fareEval(candidate)
		if err != nil {
			continue
		}
		if best == nil || fare < bestFare {
			best = candidate
			bestFare = fare
		}
	}
	if best != nil {
		if slices.Equal(best, path) {
			return best, before, nil
		}
		return best, append([]int(nil), best...), nil
	}
	// 延長候補を採用できなくても補正前の入力経路には戻さない。
	return path, before, nil
}

// specificSectionExtensions は第69条の特定区間と第157条の選択乗車区間で、
// 分岐駅まで延長すると運賃計算上の距離が短くなり得る実乗経路を返す。
func specificSectionExtensions(path []int, g graph.Graph, zones *graphio.SpecialZoneRegistry) [][]int {
	return specificSectionExtensionsForEdition(path, g, zones, false)
}

func specificSectionExtensionsForEdition(path []int, g graph.Graph, zones *graphio.SpecialZoneRegistry, edition2028 bool) [][]int {
	if g == nil || len(path) < 2 {
		return nil
	}
	var candidates [][]int
	origin, next := g.GetName(path[0]), g.GetName(path[1])
	destination, prev := g.GetName(path[len(path)-1]), g.GetName(path[len(path)-2])
	for _, section := range extensionSectionsFor(edition2028) {
		rules := section.rules
		// 第157条では券面外からの内方乗車を想定せず、着駅側だけを補う。
		var front []int
		if section.allowOrigin {
			for _, r := range rules.rules {
				if front = sectionPrefix(r.from, origin, next, g); len(front) > 0 {
					break
				}
			}
		}
		add := func(prefix, suffix []int, index int) {
			extended := slices.Concat(prefix, path, suffix)
			projected, _, matches := rules.matchingSections(extended, g)
			if len(matches) == 0 {
				return
			}
			first, last := matches[0], matches[len(matches)-1]
			shorter := func(m sectionMatch) bool {
				// 同じ区間の両端を補った場合も、入力に含まれる部分だけを比較する。
				start, end := max(m.start, len(prefix)), min(m.end, len(projected)-1-len(suffix))
				if start >= end {
					return false
				}
				to, err := resolveExtensionPath(rules.rules[m.index].to, g)
				if err != nil {
					return false
				}
				original, ok := sectionGiseiKilo(projected[start:end+1], g)
				corrected, valid := sectionGiseiKilo(to, g)
				return ok && valid && corrected < original
			}
			// 尾久から日暮里まで補うと東京山手線内が適用可能になる。
			// この場合は区間単独の距離が増えても中心駅基準では短くなり得る。
			newZone := func(before string, after int) bool {
				if zones == nil || !section.allowOrigin {
					return false
				}
				for _, z := range zones.FindZonesByStation(g.GetName(after)) {
					if !slices.ContainsFunc(zones.FindZonesByStation(before), func(old ticketdomain.SpecialZone) bool { return old.Name == z.Name }) {
						return true
					}
				}
				return false
			}
			if len(prefix) > 0 && (first.start != 0 || (!shorter(first) && !newZone(origin, extended[0]))) {
				return
			}
			if len(suffix) > 0 && (last.end != len(projected)-1 || last.index != index || (!shorter(last) && !newZone(destination, extended[len(extended)-1]))) {
				return
			}
			if !hasDuplicateTicketStation(extended, g) {
				candidates = append(candidates, extended)
			}
		}
		if len(front) > 0 {
			add(front, nil, -1)
		}
		// 長崎本線では複数の号に同じ途中駅が現れるため全候補を確認する。
		for index, r := range rules.rules {
			if !section.allowOrigin && !r.allowDestinationExtension {
				continue
			}
			back := sectionPrefix(r.from, destination, prev, g)
			if len(back) == 0 {
				continue
			}
			slices.Reverse(back)
			add(nil, back, index)
			if len(front) > 0 {
				add(front, back, index)
			}
		}
	}
	return candidates
}

// 延長判定では規則を読み取るだけなので、駅対ごとに作り直さない。
var extensionSections = []struct {
	rules       *SpecificSectionCorrector
	allowOrigin bool
}{{NewRule69Corrector(), true}, {NewRule157Corrector(), false}}

var extensionSections2028 = []struct {
	rules       *SpecificSectionCorrector
	allowOrigin bool
}{{New2028Rule69Corrector(), true}, {New2028Rule157Corrector(), false}}

func extensionSectionsFor(edition2028 bool) []struct {
	rules       *SpecificSectionCorrector
	allowOrigin bool
} {
	if edition2028 {
		return extensionSections2028
	}
	return extensionSections
}

func sectionPrefix(names []string, endpoint, next string, g graph.Graph) []int {
	i := slices.Index(names, endpoint)
	if i <= 0 || i >= len(names)-1 {
		return nil
	}
	switch next {
	case names[i+1]:
		ids, _ := resolveExtensionPath(names[:i], g)
		return ids
	case names[i-1]:
		ids, _ := resolveExtensionPath(names[i+1:], g)
		slices.Reverse(ids)
		return ids
	}
	return nil
}

func sectionGiseiKilo(path []int, g graph.Graph) (domain.DeciKilo, bool) {
	var total domain.DeciKilo
steps:
	for i, v := range path[1:] {
		for _, e := range g.GetEdges(path[i]) {
			if e.ToID == v {
				total += e.GiseiKilo
				continue steps
			}
		}
		return 0, false
	}
	return total, true
}

func sequentialRouteExtensions(path []int, g graph.Graph, zones *graphio.SpecialZoneRegistry) [][]int {
	if g == nil || zones == nil || len(path) < 2 {
		return nil
	}
	originZones := zones.FindZonesByStation(g.GetName(path[0]))
	destinationZones := zones.FindZonesByStation(g.GetName(path[len(path)-1]))
	if len(originZones) == 0 && len(destinationZones) == 0 {
		return nil
	}

	specs := make([]extensionSearchSpec, 0, len(originZones)+len(destinationZones))
	if len(originZones) > 0 && len(destinationZones) > 0 {
		for _, zone := range destinationZones {
			specs = append(specs, extensionSearchSpec{direction: extendOrigin, zone: zone})
		}
		for _, zone := range originZones {
			specs = append(specs, extensionSearchSpec{direction: extendDestination, zone: zone})
		}
	} else if len(originZones) > 0 {
		for _, zone := range originZones {
			specs = append(specs, extensionSearchSpec{direction: extendDestination, zone: zone})
		}
	} else {
		for _, zone := range destinationZones {
			specs = append(specs, extensionSearchSpec{direction: extendOrigin, zone: zone})
		}
	}

	var result [][]int
	seen := make(map[string]struct{})
	for _, spec := range specs {
		for _, candidate := range searchRouteExtension(path, g, spec) {
			key := extensionPathKey(candidate)
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			result = append(result, candidate)
		}
	}
	return result
}

func searchRouteExtension(path []int, g graph.Graph, spec extensionSearchSpec) [][]int {
	centerName, ok := graphio.ZoneCenterStations[spec.zone.Name]
	if !ok {
		return nil
	}
	centerID, ok := g.GetID(centerName)
	if !ok {
		return nil
	}
	physical := physicalGraphForExtensions(g)
	queue := []extensionSearchState{{path: append([]int(nil), path...)}}
	var result [][]int
	for len(queue) > 0 {
		state := queue[0]
		queue = queue[1:]
		currentEndpoint := state.path[len(state.path)-1]
		if spec.direction == extendOrigin {
			currentEndpoint = state.path[0]
		}
		distance, upperBound, ok := centerJREigyoKiloOnPathOrShortest(state.path, centerID, currentEndpoint, physical, g)
		if !ok {
			continue
		}
		if len(state.path) == len(path) {
			// 延長前に既に適用距離を超えているか、最大限延ばしても超えない場合は探索しない。
			if distance > spec.zone.MinDistanceDeciKilo || upperBound <= spec.zone.MinDistanceDeciKilo {
				return nil
			}
		} else if distance > spec.zone.MinDistanceDeciKilo {
			result = append(result, append([]int(nil), state.path...))
			continue
		}

		for _, edge := range physical.GetEdges(currentEndpoint) {
			addedEigyoKilo := state.addedEigyoKilo + edge.EigyoKilo
			if addedEigyoKilo > maxRouteExtensionEigyoKilo {
				continue
			}
			var next []int
			if spec.direction == extendOrigin {
				next = make([]int, 0, len(state.path)+1)
				next = append(next, edge.ToID)
				next = append(next, state.path...)
			} else {
				next = append(append([]int(nil), state.path...), edge.ToID)
			}
			if hasDuplicateTicketStation(next, g) {
				continue
			}
			queue = append(queue, extensionSearchState{path: next, addedEigyoKilo: addedEigyoKilo})
		}
	}
	return result
}

// 中心駅からのJR営業キロ（私鉄区間を除く）と、最大60km延長した場合の上限を返す。
func centerJREigyoKiloOnPathOrShortest(path []int, centerID, endpointID int, pathGraph, fallbackGraph graph.Graph) (domain.DeciKilo, domain.DeciKilo, bool) {
	if centerID == endpointID {
		return 0, maxRouteExtensionEigyoKilo, true
	}
	centerIndex := -1
	endpointIndex := -1
	for i, id := range path {
		if id == centerID {
			centerIndex = i
		}
		if id == endpointID {
			endpointIndex = i
		}
	}
	if centerIndex >= 0 && endpointIndex >= 0 {
		start, end := centerIndex, endpointIndex
		if start > end {
			start, end = end, start
		}
		// 入力経路には臨時駅などの仮想エッジが含まれる場合があります。
		// まず物理エッジで距離を計算し、物理経路だけでは解決できない
		// 既存の仮想区間がある場合だけフルグラフへフォールバックします。
		segment := path[start : end+1]
		if distance, ok := pathJREigyoKiloStrict(pathGraph, segment); ok {
			return distance, distance + maxRouteExtensionEigyoKilo, true
		}
		if fallbackGraph != nil {
			if distance, ok := pathJREigyoKiloStrict(fallbackGraph, segment); ok {
				return distance, distance + maxRouteExtensionEigyoKilo, true
			}
		}
		// 既存の一時駅など、隣接駅間を物理ショートカットで表す入力は
		// 従来の距離解決へ戻します。
		if distance, ok := pathJREigyoKilo(pathGraph, segment); ok {
			return distance, distance + maxRouteExtensionEigyoKilo, true
		}
		return 0, 0, false
	}

	shortest, err := pathGraph.FindShortestPathGisei(centerID, endpointID)
	if err != nil || shortest == nil || len(shortest.StationIDs) == 0 {
		return 0, 0, false
	}
	// 中心駅を通らないと、延長先によって擬制キロ最短経路が変わり得る。
	// edges.json の各物理区間は営業キロ ≦ 擬制キロ ≦ 営業キロの1.2倍
	// （博労町〜富士見町は0.5kmに対し0.6km）。現在の最短経路に延長分を
	// 足した擬制キロを、新しい最短経路のJR営業キロが超えることはない。
	distance, ok := pathJREigyoKilo(pathGraph, shortest.StationIDs)
	return distance, shortest.GiseiKilo + maxRouteExtensionEigyoKilo*6/5, ok
}

func pathJREigyoKilo(g graph.TopologyProvider, path []int) (domain.DeciKilo, bool) {
	var total domain.DeciKilo
	for i := 0; i+1 < len(path); {
		found := false
		// 臨時駅などの仮想エッジが入力経路に含まれていても、前後駅を
		// 結ぶ物理エッジがあれば、その物理エッジを距離計算に使います。
		// 直近の到達駅を優先し、経路上の駅順は維持します。
		for j := i + 1; j < len(path); j++ {
			for _, edge := range g.GetEdges(path[i]) {
				if edge.ToID != path[j] {
					continue
				}
				if edge.Company != domain.Other {
					total += edge.EigyoKilo
				}
				i = j
				found = true
				break
			}
			if found {
				break
			}
		}
		if !found {
			return 0, false
		}
	}
	return total, true
}

func pathJREigyoKiloStrict(g graph.TopologyProvider, path []int) (domain.DeciKilo, bool) {
	var total domain.DeciKilo
	for i := 0; i+1 < len(path); i++ {
		found := false
		for _, edge := range g.GetEdges(path[i]) {
			if edge.ToID == path[i+1] {
				if edge.Company != domain.Other {
					total += edge.EigyoKilo
				}
				found = true
				break
			}
		}
		if !found {
			return 0, false
		}
	}
	return total, true
}

func extensionPathKey(path []int) string {
	buf := make([]byte, 0, len(path)*4)
	for _, id := range path {
		buf = strconv.AppendInt(buf, int64(id), 10)
		buf = append(buf, ',')
	}
	return string(buf)
}
