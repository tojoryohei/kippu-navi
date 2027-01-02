package main

import (
	"bytes"
	"calculation-engine/internal/ticket/engine"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/usecase"
	"compress/gzip"
	"encoding/binary"
	"io"
	"log"
	"os"

	ticketgraphdata "calculation-engine/internal/graphdata"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/infra/graphio"
)

// EdgeBinary はWasmにZero-copyキャストで渡すための辺構造体。
// 16バイト固定サイズで、メモリアライメントを完全に統一。
type EdgeBinary struct {
	ToID                   int32 // 4 bytes
	EigyoKilo              int16 // 2 bytes
	GiseiKilo              int16 // 2 bytes
	Company                int16 // 2 bytes
	IsLocal                bool  // 1 byte
	IsTrainSpecificSection bool  // 1 byte
	IsBarrierFreeSection   bool  // 1 byte
	IsIcPassArea           bool  // 1 byte
	IsBoldLineArea         bool  // 1 byte
	SuburbanArea           uint8 // 1 byte
}

func main() {
	if len(os.Args) < 4 {
		log.Fatalf("使用法: precompute-ticket-wasm-data <入力edges.json> <入力運賃計算用エッジ.json>... <出力WASM_BIN>")
	}

	inputEdgesJSON := os.Args[1]
	inputFareEdgesJSON := os.Args[2 : len(os.Args)-1]
	outputWasmBin := os.Args[len(os.Args)-1]

	log.Printf("edges.jsonを読み込んでいます: %s", inputEdgesJSON)
	inEdgesFile, err := os.Open(inputEdgesJSON)
	if err != nil {
		log.Fatalf("edges.jsonのオープンに失敗しました: %v", err)
	}
	defer func() { _ = inEdgesFile.Close() }()

	inFareEdgesFiles := make([]*os.File, 0, len(inputFareEdgesJSON))
	inFareEdgesReaders := make([]io.Reader, 0, len(inputFareEdgesJSON))
	for _, path := range inputFareEdgesJSON {
		log.Printf("運賃計算用エッジを読み込んでいます: %s", path)
		file, err := os.Open(path)
		if err != nil {
			log.Fatalf("運賃計算用エッジのオープンに失敗しました (%s): %v", path, err)
		}
		inFareEdgesFiles = append(inFareEdgesFiles, file)
		inFareEdgesReaders = append(inFareEdgesReaders, file)
	}
	defer func() {
		for _, file := range inFareEdgesFiles {
			_ = file.Close()
		}
	}()

	ticketLoader := &graphio.JSONLoader{}
	g, full, err := ticketLoader.LoadSeparatedGraphs(
		[]io.Reader{inEdgesFile},
		inFareEdgesReaders,
	)
	if err != nil {
		log.Fatalf("JSONのロードに失敗しました: %v", err)
	}

	zoneRoutesBytes, err := io.ReadAll(ticketgraphdata.GetZoneRoutesReader())
	if err != nil {
		log.Fatalf("zone_routes.jsonの読み込みに失敗しました: %v", err)
	}
	zoneRoutes, err := ticketdomain.LoadZoneRoutesFromBytes(zoneRoutesBytes)
	if err != nil {
		log.Fatalf("zone_routes.jsonのパースに失敗しました: %v", err)
	}
	for _, zoneName := range zoneRoutes.ZoneNames() {
		g.GetOrAddID(zoneName)
	}

	numStations := int32(g.NumStations())
	indptr := make([]int32, numStations+1)
	var indices []int32
	var edgeData []EdgeBinary

	currEdgeCount := int32(0)
	for i := 0; i < int(numStations); i++ {
		indptr[i] = currEdgeCount
		edges := g.GetEdges(i)
		for _, e := range edges {
			indices = append(indices, int32(e.ToID))

			var eb EdgeBinary
			eb.ToID = int32(e.ToID)
			eb.EigyoKilo = int16(e.EigyoKilo)
			eb.GiseiKilo = int16(e.GiseiKilo)
			eb.Company = int16(e.Company)
			eb.IsLocal = e.IsLocal
			eb.IsTrainSpecificSection = e.IsTrainSpecificSection
			eb.IsBarrierFreeSection = e.IsBarrierFreeSection
			eb.IsIcPassArea = false // Ticketgraph currently does not track IcPassArea per edge
			eb.IsBoldLineArea = e.IsBoldLineArea
			eb.SuburbanArea = uint8(e.SuburbanArea)

			edgeData = append(edgeData, eb)
			currEdgeCount++
		}
	}
	indptr[numStations] = currEdgeCount
	numEdges := currEdgeCount

	log.Printf("駅数 = %d, 辺数 = %d", numStations, numEdges)

	// 駅名リスト (namesBlob / offsets) の構築
	nameOffsets := make([]int32, numStations+1)
	var namesBlob bytes.Buffer
	for i := 0; i < int(numStations); i++ {
		nameOffsets[i] = int32(namesBlob.Len())
		namesBlob.WriteString(g.GetName(i))
	}
	nameOffsets[numStations] = int32(namesBlob.Len())

	log.Printf("バイナリデータを書き出しています: %s", outputWasmBin)
	outFile, err := os.Create(outputWasmBin)
	if err != nil {
		log.Fatalf("出力ファイルの作成に失敗しました: %v", err)
	}
	// 1. Magic Header: 8 bytes
	magic := [8]byte{'W', 'A', 'S', 'M', 'G', 'R', 'A', 0}
	if _, err := outFile.Write(magic[:]); err != nil {
		log.Fatalf("Magicの書き込みに失敗しました: %v", err)
	}

	// 2. NumStations: 4 bytes (int32)
	if err := binary.Write(outFile, binary.LittleEndian, numStations); err != nil {
		log.Fatalf("駅数の書き込みに失敗しました: %v", err)
	}

	// 3. NumEdges: 4 bytes (int32)
	if err := binary.Write(outFile, binary.LittleEndian, numEdges); err != nil {
		log.Fatalf("辺数の書き込みに失敗しました: %v", err)
	}

	// これで合計 16バイト。16バイトのオフセットから int32 データが始まるため、アライメント適合。

	// 4. indptr: (numStations + 1) * 4 bytes
	if err := binary.Write(outFile, binary.LittleEndian, indptr); err != nil {
		log.Fatalf("indptrの書き込みに失敗しました: %v", err)
	}

	// 5. indices: numEdges * 4 bytes
	if err := binary.Write(outFile, binary.LittleEndian, indices); err != nil {
		log.Fatalf("indicesの書き込みに失敗しました: %v", err)
	}

	// 6. edgeData: numEdges * 16 bytes
	if err := binary.Write(outFile, binary.LittleEndian, edgeData); err != nil {
		log.Fatalf("edgeDataの書き込みに失敗しました: %v", err)
	}

	// 7. nameOffsets: (numStations + 1) * 4 bytes
	if err := binary.Write(outFile, binary.LittleEndian, nameOffsets); err != nil {
		log.Fatalf("nameOffsetsの書き込みに失敗しました: %v", err)
	}

	// 8. namesBlob: string length bytes
	if _, err := outFile.Write(namesBlob.Bytes()); err != nil {
		log.Fatalf("namesBlobの書き込みに失敗しました: %v", err)
	}
	if err := writeSuburbanTables(outFile, full); err != nil {
		log.Fatalf("近郊区間データの生成に失敗しました: %v", err)
	}
	if err := outFile.Close(); err != nil {
		log.Fatalf("出力ファイルのクローズに失敗しました: %v", err)
	}

	log.Println("Wasm用事前計算データが完了しました。")
}

// 年版ごとに独立して生成し、既存のグラフと同じファイルで配信する。
func writeSuburbanTables(w io.Writer, full *graph.RailwayGraph) error {
	zones, err := graphio.LoadSpecialZones()
	if err != nil {
		return err
	}
	_, next, err := (&graphio.JSONLoader{}).LoadSeparatedGraphs([]io.Reader{ticketgraphdata.GetEdges2028Reader()}, ticketgraphdata.GetFareGraphEdgeReaders2028())
	if err != nil {
		return err
	}
	previous := graphio.ZoneCenterStations["大阪市内"]
	defer func() { graphio.ZoneCenterStations["大阪市内"] = previous }()
	compressed := gzip.NewWriter(w)
	var base *usecase.SuburbanTable
	for i, g := range []*graph.RailwayGraph{full, next} {
		year := uint16(2026)
		if i == 1 {
			year = 2028
			graphio.ZoneCenterStations["大阪市内"] = "新大阪"
		}
		log.Printf("%d年版の近郊区間の運賃と距離を計算しています", year)
		g.EnablePathCache()
		_, corrector, err := engine.NewEvaluator(g, zones, year)
		if err != nil {
			return err
		}
		table, err := corrector.BuildSuburbanTable(g)
		if err != nil {
			return err
		}
		if err := table.WriteDelta(compressed, year, base); err != nil {
			return err
		}
		base = table
	}
	return compressed.Close()
}
