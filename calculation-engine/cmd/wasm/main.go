//go:build js && wasm

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"syscall/js"
	"unsafe"

	"calculation-engine/internal/domain"
	"calculation-engine/internal/graphdata"
	passdomain "calculation-engine/internal/pass/domain"
	passfare "calculation-engine/internal/pass/fare"
	passgraph "calculation-engine/internal/pass/graph"
	passfareio "calculation-engine/internal/pass/infra/fareio"
	passusecase "calculation-engine/internal/pass/usecase"
	ticketdomain "calculation-engine/internal/ticket/domain"
	ticketfare "calculation-engine/internal/ticket/fare"
	ticketgraph "calculation-engine/internal/ticket/graph"
	ticketfareio "calculation-engine/internal/ticket/infra/fareio"
	ticketgraphio "calculation-engine/internal/ticket/infra/graphio"
	ticketusecase "calculation-engine/internal/ticket/usecase"
)

// passTempBuffer は定期券JSから書き込まれるバッファ
var passTempBuffer []byte

// ticketTempBuffer は乗車券JSから書き込まれるバッファ
var ticketTempBuffer []byte

var passGraphInitialized bool

var passBaseGraph *passgraph.RailwayGraph
var icGraph *passgraph.RailwayGraph
var passBaseAmountCalc *passusecase.CalculateAmount
var passBaseAmountCalc2028 *passusecase.CalculateAmount
var passIcAmountCalc *passusecase.CalculateAmount
var bypassRules []passdomain.ResolvedBypassRule
var wholeSectionRules []passdomain.ResolvedBypassRule

// 乗車券用のグローバルコンポーネント
var ticketFullGraph *ticketgraph.RailwayGraph
var ticketSearchGraph *ticketgraph.RailwayGraph
var ticketAmountCalc *ticketusecase.CalculateAmount
var ticketApplier *ticketusecase.SpecialZoneApplier
var ticketSegmentEvaluator *ticketusecase.TicketSegmentEvaluator
var ticketCorrector *ticketusecase.PipelineCorrector
var ticketRouteExtensions *ticketusecase.RouteExtensionMatcher
var ticketZoneRegistry *ticketgraphio.SpecialZoneRegistry
var ticketGraphInitialized bool

var ticketFareEditions = map[string]ticketFareEditionEngine{}

type ticketFareEditionEngine struct {
	graph       *ticketgraph.RailwayGraph
	searchGraph *ticketgraph.RailwayGraph
	corrector   *ticketusecase.PipelineCorrector
	evaluator   *ticketusecase.TicketSegmentEvaluator
	extensions  *ticketusecase.RouteExtensionMatcher
	osakaCenter string
}

// EdgeBinary はバイナリデータ内の辺表現 (16 bytes)
type EdgeBinary struct {
	ToID                   int32
	EigyoKilo              int16
	GiseiKilo              int16
	Company                int16
	IsLocal                bool
	IsTrainSpecificSection bool
	IsBarrierFreeSection   bool
	IsIcPassArea           bool
	IsBoldLineArea         bool
	SuburbanArea           uint8
}

// WasmGraph は初期化時にバイナリから駅名と辺を読み取ります。
type WasmGraph struct {
	lineByPair  map[[2]int]string
	numStations int32
	indptr      []int32
	edgeData    []EdgeBinary
	nameOffsets []int32
	namesBlob   []byte
}

func (g *WasmGraph) GetEdges(stationID int) []passdomain.PassEdge {
	if stationID < 0 || stationID >= int(g.numStations) {
		return nil
	}
	start := g.indptr[stationID]
	end := g.indptr[stationID+1]
	ebs := g.edgeData[start:end]

	edges := make([]passdomain.PassEdge, len(ebs))
	for i, eb := range ebs {
		edges[i] = passdomain.PassEdge{
			Edge: domain.Edge{
				FromID:                 stationID,
				ToID:                   int(eb.ToID),
				EigyoKilo:              domain.DeciKilo(eb.EigyoKilo),
				GiseiKilo:              domain.DeciKilo(eb.GiseiKilo),
				Company:                domain.CompanyID(eb.Company),
				IsLocal:                eb.IsLocal,
				IsTrainSpecificSection: eb.IsTrainSpecificSection,
				IsBarrierFreeSection:   eb.IsBarrierFreeSection,
				SuburbanArea:           domain.SuburbanAreaID(eb.SuburbanArea),
			},
			Line:           g.lineByPair[[2]int{stationID, int(eb.ToID)}],
			IsIcPassArea:   eb.IsIcPassArea,
			IsBoldLineArea: eb.IsBoldLineArea,
		}
	}
	return edges
}

func (g *WasmGraph) GetName(id int) string {
	if id < 0 || id >= int(g.numStations) {
		return ""
	}
	start := g.nameOffsets[id]
	end := g.nameOffsets[id+1]
	return string(g.namesBlob[start:end])
}

// 定期券用JavaScript バインディング
func preparePassGraphBuffer(this js.Value, args []js.Value) interface{} {
	size := args[0].Int()
	passTempBuffer = make([]byte, size)
	ptr := uintptr(unsafe.Pointer(&passTempBuffer[0]))
	return js.ValueOf(int(ptr))
}

func initPassGraphFromBuffer(this js.Value, args []js.Value) interface{} {
	passGraphInitialized = false
	if len(passTempBuffer) < 16 {
		return js.ValueOf("error: バッファーが小さすぎます")
	}

	magic := string(passTempBuffer[:8])
	if magic != "WASMGRA\x00" {
		return js.ValueOf(fmt.Sprintf("error: マジックヘッダーが不正です: %q", magic))
	}

	numStations := *(*int32)(unsafe.Pointer(&passTempBuffer[8]))
	numEdges := *(*int32)(unsafe.Pointer(&passTempBuffer[12]))

	offsetIndptr := 16
	offsetIndices := offsetIndptr + int(numStations+1)*4
	offsetEdgeData := offsetIndices + int(numEdges)*4
	offsetNameOffsets := offsetEdgeData + int(numEdges)*16
	offsetNamesBlob := offsetNameOffsets + int(numStations+1)*4

	indptr := unsafe.Slice((*int32)(unsafe.Pointer(&passTempBuffer[offsetIndptr])), numStations+1)
	edgeData := unsafe.Slice((*EdgeBinary)(unsafe.Pointer(&passTempBuffer[offsetEdgeData])), numEdges)
	nameOffsets := unsafe.Slice((*int32)(unsafe.Pointer(&passTempBuffer[offsetNameOffsets])), numStations+1)
	namesBlob := passTempBuffer[offsetNamesBlob : offsetNamesBlob+int(nameOffsets[numStations])]

	nameMap := make(map[string]int32, numStations)
	for i := 0; i < int(numStations); i++ {
		start := nameOffsets[i]
		end := nameOffsets[i+1]
		name := string(namesBlob[start:end])
		nameMap[name] = int32(i)
	}

	// バイナリ形式には路線コードがないため、同梱の駅間データから補う。
	var lineRecords []struct {
		Line     string `json:"line"`
		Station0 string `json:"station0"`
		Station1 string `json:"station1"`
	}
	if err := json.NewDecoder(graphdata.GetEdgesReader()).Decode(&lineRecords); err != nil {
		return js.ValueOf(fmt.Sprintf("error: 定期券の路線データを読み込めませんでした: %v", err))
	}
	lineByPair := make(map[[2]int]string, len(lineRecords)*2)
	for _, record := range lineRecords {
		from, ok0 := nameMap[record.Station0]
		to, ok1 := nameMap[record.Station1]
		if ok0 && ok1 {
			lineByPair[[2]int{int(from), int(to)}] = record.Line
			lineByPair[[2]int{int(to), int(from)}] = record.Line
		}
	}
	passWasmGraph := &WasmGraph{
		lineByPair:  lineByPair,
		numStations: numStations,
		indptr:      indptr,
		edgeData:    edgeData,
		nameOffsets: nameOffsets,
		namesBlob:   namesBlob,
	}

	// passBaseGraph の構築
	passBaseGraph = &passgraph.RailwayGraph{
		FastGraph: &passgraph.FastGraph{
			Edges: make([][]passdomain.PassEdge, numStations),
		},
		StationNameIDMapper: &passgraph.StationNameIDMapper{
			NameToID: make(map[string]int, numStations),
			IDToName: make([]string, numStations),
		},
	}
	for i := 0; i < int(numStations); i++ {
		name := passWasmGraph.GetName(i)
		passBaseGraph.IDToName[i] = name
		passBaseGraph.NameToID[name] = i
		passBaseGraph.Edges[i] = passWasmGraph.GetEdges(i)
	}

	// icGraph の構築
	passBaseGraph.AssignGroupIDs()
	ic, err := passgraph.NewIcPassGraph(passBaseGraph)
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: IC定期券グラフの生成に失敗しました: %v", err))
	}
	icGraph = ic

	// passBaseAmountCalc の構築
	passBaseCalcs, err := passfareio.NewCalculators(passBaseGraph)
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 定期券運賃レジストリーの初期化に失敗しました: %v", err))
	}

	passAddonFareReg := passfare.NewAddonRegistry()
	passAddonFareReg.Register("南千歳", "新千歳空港", passdomain.PassPrice{OneMonth: 660, ThreeMonth: 1880, SixMonth: 3180})
	passAddonFareReg.Register("日根野", "りんくうタウン", passdomain.PassPrice{OneMonth: 4690, ThreeMonth: 13320, SixMonth: 22440})
	passAddonFareReg.Register("日根野", "関西空港", passdomain.PassPrice{OneMonth: 6640, ThreeMonth: 18900, SixMonth: 31820})
	passAddonFareReg.Register("りんくうタウン", "関西空港", passdomain.PassPrice{OneMonth: 5010, ThreeMonth: 14250, SixMonth: 24000})
	passAddonFareReg.Register("児島", "宇多津", passdomain.PassPrice{OneMonth: 1610, ThreeMonth: 4600, SixMonth: 8170})
	passAddonFareReg.Register("田吉", "宮崎空港", passdomain.PassPrice{OneMonth: 3840, ThreeMonth: 10960, SixMonth: 18680})

	passAddonFareReg.ResolveIDs(func(name string) (int, bool) {
		return passBaseGraph.GetID(name)
	})

	passAddonChargeReg := passfare.NewAddonRegistry()
	passAddonChargeReg.Register("博多", "博多南", passdomain.PassPrice{OneMonth: 4680, ThreeMonth: 13340, SixMonth: 25270})
	passAddonChargeReg.ResolveIDs(func(name string) (int, bool) {
		return passBaseGraph.GetID(name)
	})

	passPrivateFareReg, err := passfareio.NewPrivateFareRegistry()
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 会社線の定期券運賃レジストリーの初期化に失敗しました: %v", err))
	}

	passBaseAmountCalc = passusecase.NewCalculateAmount(
		passBaseGraph,
		passBaseCalcs.Registry,
		passAddonFareReg,
		passAddonChargeReg,
		passBaseCalcs.TrainSpecific,
		passBaseCalcs.SpecificRoute,
		passBaseCalcs.AdjustedRoute,
		passPrivateFareReg,
	)

	passBaseCalcs2028, err := passfareio.New2028Calculators(passBaseGraph)
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 2028年版定期券運賃レジストリーの初期化に失敗しました: %v", err))
	}
	passBaseAmountCalc2028 = passusecase.NewCalculateAmount(
		passBaseGraph,
		passBaseCalcs2028.Registry,
		passAddonFareReg,
		passAddonChargeReg,
		passBaseCalcs2028.TrainSpecific,
		passBaseCalcs2028.SpecificRoute,
		passBaseCalcs2028.AdjustedRoute,
		passPrivateFareReg,
	)
	passBaseAmountCalc2028.Enable2028()

	// passIcAmountCalc の構築
	passIcCalcs, err := passfareio.NewCalculators(icGraph)
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: IC定期券運賃レジストリーの初期化に失敗しました: %v", err))
	}
	passIcAmountCalc = passusecase.NewCalculateAmount(
		icGraph,
		passIcCalcs.Registry,
		passAddonFareReg,
		passAddonChargeReg,
		passIcCalcs.TrainSpecific,
		passIcCalcs.SpecificRoute,
		passIcCalcs.AdjustedRoute,
		passPrivateFareReg,
	)

	// 特例ルールの設定
	passBypassReg := passdomain.NewDefaultBypassRegistry()
	bypassRules, err = passBypassReg.ResolveIDs(func(name string) (int, bool) {
		return passBaseGraph.GetID(name)
	})
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 駅IDの解決に失敗しました: %v", err))
	}

	wholeSectionRules, err = passdomain.NewWholeSectionCandidateRegistry().ResolveIDs(passBaseGraph.GetID)
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 定期券補正候補区間の駅ID解決に失敗しました: %v", err))
	}

	// 初期化完了に伴い、一時バッファへのピン留めを解除しGCに開放
	passTempBuffer = nil
	passGraphInitialized = true

	return js.ValueOf(true)
}

func main() {
	c := make(chan struct{})

	js.Global().Set("preparePassGraphBuffer", js.FuncOf(preparePassGraphBuffer))
	js.Global().Set("initPassGraphFromBuffer", js.FuncOf(initPassGraphFromBuffer))
	js.Global().Set("prepareTicketGraphBuffer", js.FuncOf(prepareTicketGraphBuffer))
	js.Global().Set("initTicketGraphFromBuffer", js.FuncOf(initTicketGraphFromBuffer))
	js.Global().Set("reconstructAndCalculatePass", js.FuncOf(reconstructAndCalculatePass))
	js.Global().Set("reconstructAndCalculateTicket", js.FuncOf(reconstructAndCalculateTicket))
	js.Global().Set("calculateRoutePass", js.FuncOf(calculateRoutePass))
	js.Global().Set("calculateRouteSplitPass", js.FuncOf(calculateRouteSplitPass))
	js.Global().Set("calculateRouteTicket", js.FuncOf(calculateRouteTicket))
	js.Global().Set("calculateRouteSplitTicket", js.FuncOf(calculateRouteSplitTicket))
	js.Global().Set("calculateOptimalSplitTicket", js.FuncOf(calculateOptimalSplitTicket))
	js.Global().Set("calculateOptimalSplitPass", js.FuncOf(calculateOptimalSplitPass))

	<-c
}

// 乗車券用のJSバインディング
func prepareTicketGraphBuffer(this js.Value, args []js.Value) interface{} {
	size := args[0].Int()
	ticketTempBuffer = make([]byte, size)
	ptr := uintptr(unsafe.Pointer(&ticketTempBuffer[0]))
	return js.ValueOf(int(ptr))
}

func initTicketGraphFromBuffer(this js.Value, args []js.Value) interface{} {
	ticketGraphInitialized = false
	if len(ticketTempBuffer) < 16 {
		return js.ValueOf("error: バッファーが小さすぎます")
	}

	magic := string(ticketTempBuffer[:8])
	if magic != "WASMGRA\x00" {
		return js.ValueOf(fmt.Sprintf("error: マジックヘッダーが不正です: %q", magic))
	}

	numStations := *(*int32)(unsafe.Pointer(&ticketTempBuffer[8]))
	numEdges := *(*int32)(unsafe.Pointer(&ticketTempBuffer[12]))

	offsetIndptr := 16
	offsetIndices := offsetIndptr + int(numStations+1)*4
	offsetEdgeData := offsetIndices + int(numEdges)*4
	offsetNameOffsets := offsetEdgeData + int(numEdges)*16
	offsetNamesBlob := offsetNameOffsets + int(numStations+1)*4

	indptr := unsafe.Slice((*int32)(unsafe.Pointer(&ticketTempBuffer[offsetIndptr])), numStations+1)
	edgeData := unsafe.Slice((*EdgeBinary)(unsafe.Pointer(&ticketTempBuffer[offsetEdgeData])), numEdges)
	nameOffsets := unsafe.Slice((*int32)(unsafe.Pointer(&ticketTempBuffer[offsetNameOffsets])), numStations+1)
	namesBlob := ticketTempBuffer[offsetNamesBlob : offsetNamesBlob+int(nameOffsets[numStations])]

	ticketWasmGraph := &WasmGraph{
		numStations: numStations,
		indptr:      indptr,
		edgeData:    edgeData,
		nameOffsets: nameOffsets,
		namesBlob:   namesBlob,
	}

	ticketFullGraph = &ticketgraph.RailwayGraph{
		FastGraph: &ticketgraph.FastGraph{
			Edges:              make([][]ticketdomain.TicketEdge, numStations),
			PhysicalEdgeCounts: make([]int, numStations),
		},
		StationNameIDMapper: &ticketgraph.StationNameIDMapper{
			NameToID: make(map[string]int, numStations),
			IDToName: make([]string, numStations),
		},
	}
	for i := 0; i < int(numStations); i++ {
		name := ticketWasmGraph.GetName(i)
		ticketFullGraph.IDToName[i] = name
		ticketFullGraph.NameToID[name] = i
		// WasmGraph から PassEdge を取り出し、TicketEdge に変換する
		passEdges := ticketWasmGraph.GetEdges(i)
		ticketEdges := make([]ticketdomain.TicketEdge, len(passEdges))
		for j, pe := range passEdges {
			ticketEdges[j] = ticketdomain.TicketEdge{
				Edge:           pe.Edge,
				IsBoldLineArea: pe.IsBoldLineArea,
			}
		}
		ticketFullGraph.Edges[i] = ticketEdges
		ticketFullGraph.PhysicalEdgeCounts[i] = len(ticketEdges)
	}
	if err := (&ticketgraphio.JSONLoader{}).AddVirtualEdges(ticketFullGraph, graphdata.GetFareGraphEdgeReaders()...); err != nil {
		return js.ValueOf(fmt.Sprintf("error: 乗車券用の仮想辺の追加に失敗しました: %v", err))
	}
	ticketSearchGraph2028, ticketFullGraph2028, err := (&ticketgraphio.JSONLoader{}).LoadSeparatedGraphs(
		[]io.Reader{graphdata.GetEdges2028Reader()},
		graphdata.GetFareGraphEdgeReaders2028(),
	)
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 2028年版乗車券グラフの読み込みに失敗しました: %v", err))
	}
	ticketFullGraph.EnablePathCache()
	ticketFullGraph2028.EnablePathCache()
	ticketSearchGraph = ticketgraph.NewPhysicalGraphView(ticketFullGraph)

	// 乗車券コンポーネント初期化
	zoneRoutesBytes, err := io.ReadAll(graphdata.GetZoneRoutesReader())
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 特定都区市内の経路データの読み込みに失敗しました: %v", err))
	}
	ticketZoneRoutes, err := ticketdomain.LoadZoneRoutesFromBytes(zoneRoutesBytes)
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 乗車券の特定都区市内の経路データの読み込みに失敗しました: %v", err))
	}

	arBytes, err := io.ReadAll(graphdata.GetArticle70RoutesReader())
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 第70条の経路データの読み込みに失敗しました: %v", err))
	}
	ticketArticle70Routes, err := ticketdomain.LoadArticle70RoutesFromBytes(arBytes)
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 乗車券の第70条の経路データの読み込みに失敗しました: %v", err))
	}

	ticketZoneReg, err := ticketgraphio.LoadSpecialZones()
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 特定都区市内データの読み込みに失敗しました: %v", err))
	}
	ticketZoneRegistry = ticketZoneReg
	for _, z := range ticketZoneReg.Zones {
		ticketFullGraph.GetOrAddID(z.Name)
		ticketFullGraph2028.GetOrAddID(z.Name)
	}
	for _, zoneName := range ticketZoneRoutes.ZoneNames() {
		ticketFullGraph.GetOrAddID(zoneName)
		ticketFullGraph2028.GetOrAddID(zoneName)
	}

	ticketFareReg := ticketfare.NewRegistry()
	ticketFareioReg, err := ticketfareio.NewRegistry()
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 乗車券運賃データの読み込みに失敗しました: %v", err))
	}
	ticketRouteExtensions, err = ticketusecase.NewRouteExtensionMatcherIDs(ticketfareio.GetGeneratedRouteExtensions(), ticketFullGraph)
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 経路延長データの初期化に失敗しました: %v", err))
	}

	ticketSpecificMatcher := ticketfare.NewPathMatcher()
	for _, f := range ticketFareioReg.GetSpecificFares() {
		ids := make([]int, 0, len(f.Path))
		for _, name := range f.Path {
			id, ok := ticketFullGraph.GetID(name)
			if ok {
				ids = append(ids, id)
			}
		}
		if len(ids) == len(f.Path) {
			if err := ticketSpecificMatcher.Insert(ids, f.Fare); err != nil {
				return js.ValueOf(fmt.Sprintf("エラー: 特定運賃の登録に失敗しました (経路: %v): %v", f.Path, err))
			}
		}
	}

	ticketAdjustedMatcher := ticketfare.NewPathMatcher()
	for _, f := range ticketFareioReg.GetAdjustedFares() {
		ids := make([]int, 0, len(f.Path))
		for _, name := range f.Path {
			id, ok := ticketFullGraph.GetID(name)
			if ok {
				ids = append(ids, id)
			}
		}
		if len(ids) == len(f.Path) {
			if err := ticketAdjustedMatcher.Insert(ids, f.Fare); err != nil {
				return js.ValueOf(fmt.Sprintf("エラー: 調整運賃の登録に失敗しました (経路: %v): %v", f.Path, err))
			}
		}
	}

	ticketAddonFareReg := ticketfare.NewAddonRegistry()
	ticketAddonFareReg.Register("南千歳", "新千歳空港", 20)
	ticketAddonFareReg.Register("日根野", "りんくうタウン", 160)
	ticketAddonFareReg.Register("りんくうタウン", "関西空港", 170)
	ticketAddonFareReg.Register("日根野", "関西空港", 220)
	ticketAddonFareReg.Register("児島", "宇多津", 110)
	ticketAddonFareReg.Register("田吉", "宮崎空港", 130)

	if err := ticketAddonFareReg.ResolveIDs(func(name string) (int, bool) {
		return ticketFullGraph.GetID(name)
	}); err != nil {
		return js.ValueOf(fmt.Sprintf("error: 乗車券の加算運賃の解決に失敗しました: %v", err))
	}

	ticketPrivateFareReg, err := ticketfareio.NewPrivateFareRegistry()
	if err != nil {
		return js.ValueOf(fmt.Sprintf("error: 会社線運賃の読み込みに失敗しました: %v", err))
	}

	ticketTrainSpecificCalc := ticketfare.NewTrainSpecificSectionCalculator()

	ticketAmountCalc = ticketusecase.NewCalculateAmount(
		ticketFullGraph,
		ticketFareReg,
		ticketAddonFareReg,
		ticketTrainSpecificCalc,
		ticketSpecificMatcher,
		ticketAdjustedMatcher,
		ticketPrivateFareReg,
		ticketZoneRoutes,
	)

	ticketApplier = ticketusecase.NewSpecialZoneApplier(ticketFullGraph, ticketZoneReg)
	ticketSegmentEvaluator = ticketusecase.NewTicketSegmentEvaluator(
		ticketAmountCalc,
		ticketApplier,
		ticketusecase.NewPostZoneCleanupCorrector(),
		ticketZoneReg,
		ticketFullGraph,
	)

	// 経路補正候補を、運賃特例適用後の通常モードの運賃で比較する。
	// Correctorには物理経路だけを返すため、評価器が返す変換後経路は破棄する。
	fareEval := func(path []int) (int, error) {
		res, _, err := ticketSegmentEvaluator.ExecuteWithMode(path, "normal")
		if err != nil {
			return 0, err
		}
		return res.TotalAmount(), nil
	}

	ticketCorrector = ticketusecase.NewPipelineCorrector(
		ticketusecase.NewSuburbanAreaCorrector(fareEval),
		ticketusecase.NewShinkansenOverlapCorrector(),
		ticketusecase.NewRule43_2Corrector(),
		ticketusecase.NewRule69Corrector(),
		ticketusecase.NewRule157Corrector(),
		ticketusecase.NewArticle70Corrector(ticketArticle70Routes),
	)

	ticketSegmentEvaluator.SetSplitCorrector(ticketCorrector, ticketRouteExtensions)

	ticketFareEditions["2026"] = ticketFareEditionEngine{
		graph:       ticketFullGraph,
		searchGraph: ticketSearchGraph,
		corrector:   ticketCorrector,
		evaluator:   ticketSegmentEvaluator,
		extensions:  ticketRouteExtensions,
		osakaCenter: "大阪",
	}
	if err := initFareEdition2028(ticketFullGraph2028, ticketSearchGraph2028, ticketArticle70Routes, ticketAddonFareReg, ticketPrivateFareReg); err != nil {
		return js.ValueOf(fmt.Sprintf("error: 2028年版運賃の初期化に失敗しました: %v", err))
	}

	ticketSearchGraph.AssignGroupIDs()
	ticketGraphInitialized = true

	// 初期化完了に伴い、一時バッファへのピン留めを解除しGCに開放
	ticketTempBuffer = nil

	return js.ValueOf("ok")
}

func wasmError(err error) interface{} {
	// 内部の駅IDや処理名は画面に出さない。
	message := err.Error()
	if errors.Is(err, domain.ErrEdgeNotFound) {
		message = "指定された経路に直接つながっていない駅があります。経路を確認してください。"
	}
	data, _ := json.Marshal(map[string]string{"error": message})
	return js.ValueOf(string(data))
}

func visitCombinations[T any](candidates [][]T, emit func([]T)) {
	if len(candidates) == 0 {
		return
	}
	current := make([]T, len(candidates))
	var walk func(int)
	walk = func(depth int) {
		if depth == len(candidates) {
			emit(current)
			return
		}
		for _, candidate := range candidates[depth] {
			current[depth] = candidate
			walk(depth + 1)
		}
	}
	walk(0)
}

func resultCallback(args []js.Value, index int) func(any) {
	if len(args) <= index || args[index].Type() != js.TypeFunction {
		return nil
	}
	return func(value any) {
		data, err := json.Marshal(value)
		if err != nil {
			panic(err)
		}
		args[index].Invoke(string(data))
	}
}

func automaticSplitError(err error) interface{} {
	if errors.Is(err, domain.ErrNoPathExists) {
		return wasmError(errors.New(domain.DisconnectedRouteErrorMessage))
	}
	return wasmError(err)
}

func normalizeFareEdition(edition string) string {
	switch edition {
	case "2028":
		return "2028"
	default:
		return "2026"
	}
}

func ticketCalculatorForEdition(edition string) (*ticketusecase.RouteTicketCalculator, func()) {
	engine, ok := ticketFareEditions[normalizeFareEdition(edition)]
	if !ok {
		engine = ticketFareEditions["2026"]
	}
	previous := ticketgraphio.ZoneCenterStations["大阪市内"]
	ticketgraphio.ZoneCenterStations["大阪市内"] = engine.osakaCenter
	calculator := ticketusecase.NewRouteTicketCalculator(engine.graph, engine.corrector, engine.evaluator, engine.extensions, ticketZoneRegistry)
	calculator.SetEdition2028(normalizeFareEdition(edition) == "2028")
	return calculator, func() {
		ticketgraphio.ZoneCenterStations["大阪市内"] = previous
	}
}

func initFareEdition2028(
	graph *ticketgraph.RailwayGraph,
	searchGraph *ticketgraph.RailwayGraph,
	article70 *ticketdomain.Article70Routes,
	addonReg *ticketfare.AddonRegistry,
	privateReg *ticketfareio.PrivateFareRegistry,
) error {
	zoneRoutesBytes, err := io.ReadAll(graphdata.GetZoneRoutes2028Reader())
	if err != nil {
		return fmt.Errorf("2028年版の特定都区市内の経路データの読み込みに失敗しました: %w", err)
	}
	zoneRoutes, err := ticketdomain.LoadZoneRoutesFromBytes(zoneRoutesBytes)
	if err != nil {
		return fmt.Errorf("2028年版の特定都区市内の経路データの解析に失敗しました: %w", err)
	}
	for _, zoneName := range zoneRoutes.ZoneNames() {
		graph.GetOrAddID(zoneName)
	}
	extensions, err := ticketusecase.NewRouteExtensionMatcherIDs(ticketfareio.GetGeneratedRouteExtensions(), graph)
	if err != nil {
		return fmt.Errorf("2028年版の経路延長データの初期化に失敗しました: %w", err)
	}
	fareio2028, err := ticketfareio.New2028Registry()
	if err != nil {
		return err
	}
	adjustedMatcher := ticketfare.NewPathMatcher()
	for _, f := range fareio2028.GetAdjustedFares() {
		ids := make([]int, 0, len(f.Path))
		for _, name := range f.Path {
			id, ok := graph.GetID(name)
			if ok {
				ids = append(ids, id)
			}
		}
		if len(ids) == len(f.Path) {
			if err := adjustedMatcher.Insert(ids, f.Fare); err != nil {
				return fmt.Errorf("2028年版調整運賃の登録に失敗しました (経路: %v): %w", f.Path, err)
			}
		}
	}
	specificMatcher := ticketfare.NewPathMatcher()
	for _, f := range fareio2028.GetSpecificFares() {
		ids := make([]int, 0, len(f.Path))
		missing := false
		for _, name := range f.Path {
			id, ok := graph.GetID(name)
			if !ok {
				missing = true
				break
			}
			ids = append(ids, id)
		}
		if missing {
			continue
		}
		if err := specificMatcher.Insert(ids, f.Fare); err != nil {
			return fmt.Errorf("2028年版特定運賃の登録に失敗しました (経路: %v): %w", f.Path, err)
		}
	}

	amountCalc := ticketusecase.NewCalculateAmount(
		graph,
		ticketfare.New2028Registry(),
		addonReg,
		ticketfare.New2028TrainSpecificSectionCalculator(),
		specificMatcher,
		adjustedMatcher,
		privateReg,
		zoneRoutes,
	)
	amountCalc.Enable2028()

	applier := ticketusecase.NewSpecialZoneApplier(graph, ticketZoneRegistry)
	applier.UnifyOsakaCityRules()
	evaluator := ticketusecase.New2028TicketSegmentEvaluator(
		amountCalc,
		applier,
		ticketusecase.NewPostZoneCleanupCorrector(),
		ticketZoneRegistry,
		graph,
	)
	fareEval := func(path []int) (int, error) {
		previous := ticketgraphio.ZoneCenterStations["大阪市内"]
		ticketgraphio.ZoneCenterStations["大阪市内"] = "新大阪"
		defer func() { ticketgraphio.ZoneCenterStations["大阪市内"] = previous }()
		res, _, err := evaluator.ExecuteWithMode(path, "normal")
		if err != nil {
			return 0, err
		}
		return res.TotalAmount(), nil
	}
	corrector := ticketusecase.NewPipelineCorrector(
		ticketusecase.New2028SuburbanAreaCorrector(fareEval),
		ticketusecase.New2028ShinkansenOverlapCorrector(),
		ticketusecase.NewRule43_2Corrector(),
		ticketusecase.New2028Rule69Corrector(),
		ticketusecase.New2028Rule157Corrector(),
		ticketusecase.New2028Article70Corrector(article70),
	)
	evaluator.SetSplitCorrector(corrector, extensions)
	ticketFareEditions["2028"] = ticketFareEditionEngine{
		graph:       graph,
		searchGraph: searchGraph,
		corrector:   corrector,
		evaluator:   evaluator,
		extensions:  extensions,
		osakaCenter: "新大阪",
	}
	return nil
}
