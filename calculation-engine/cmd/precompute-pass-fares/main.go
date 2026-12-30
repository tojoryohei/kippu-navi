package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"runtime"
	"sync"
	"sync/atomic"

	"calculation-engine/internal/domain"
	passdomain "calculation-engine/internal/pass/domain"
	fare "calculation-engine/internal/pass/fare"
	"calculation-engine/internal/pass/graph"
	"calculation-engine/internal/pass/infra/fareio"
	"calculation-engine/internal/pass/infra/graphio"
	"calculation-engine/internal/pass/usecase"
)

func main() {
	if err := run(os.Args); err != nil {
		log.Fatalf("エラーが発生しました: %v", err)
	}
	log.Println("事前計算が完了しました。")
}

func run(args []string) (runErr error) {
	if len(args) < 3 {
		return fmt.Errorf("使用法: precompute-pass-fares <入力JSON> <出力SERVER_BIN>")
	}

	inputJSON := args[1]
	outputServerBin := args[2]

	log.Printf("JSONファイルを読み込んでいます: %s", inputJSON)
	inFile, err := os.Open(inputJSON)
	if err != nil {
		return fmt.Errorf("JSONファイルのオープンに失敗しました: %w", err)
	}
	defer func() { _ = inFile.Close() }()

	jsonLoader := &graphio.JSONLoader{}
	baseGraph, err := jsonLoader.Load(inFile)
	if err != nil {
		return fmt.Errorf("JSONの読み込みに失敗しました: %w", err)
	}

	numStations := baseGraph.NumStations()
	log.Printf("駅数 = %d", numStations)

	// 運賃計算機の初期化
	calcs, err := fareio.NewCalculators(baseGraph)
	if err != nil {
		return fmt.Errorf("運賃計算レジストリの初期化に失敗しました: %w", err)
	}

	// 加算運賃の登録（本番と同様）
	addonFareReg := fare.NewAddonRegistry()
	addonFareReg.Register("南千歳", "新千歳空港", passdomain.PassPrice{OneMonth: 660, ThreeMonth: 1880, SixMonth: 3180})
	addonFareReg.Register("日根野", "りんくうタウン", passdomain.PassPrice{OneMonth: 4690, ThreeMonth: 13320, SixMonth: 22440})
	addonFareReg.Register("日根野", "関西空港", passdomain.PassPrice{OneMonth: 6640, ThreeMonth: 18900, SixMonth: 31820})
	addonFareReg.Register("りんくうタウン", "関西空港", passdomain.PassPrice{OneMonth: 5010, ThreeMonth: 14250, SixMonth: 24000})
	addonFareReg.Register("児島", "宇多津", passdomain.PassPrice{OneMonth: 1610, ThreeMonth: 4600, SixMonth: 8170})
	addonFareReg.Register("田吉", "宮崎空港", passdomain.PassPrice{OneMonth: 3840, ThreeMonth: 10960, SixMonth: 18680})

	if err := addonFareReg.ResolveIDs(func(name string) (int, bool) {
		return baseGraph.GetID(name)
	}); err != nil {
		return fmt.Errorf("加算運賃のID解決に失敗しました: %w", err)
	}

	// 特急料金の登録
	addonChargeReg := fare.NewAddonRegistry()
	addonChargeReg.Register("博多", "博多南", passdomain.PassPrice{OneMonth: 4680, ThreeMonth: 13340, SixMonth: 25270})

	if err := addonChargeReg.ResolveIDs(func(name string) (int, bool) {
		return baseGraph.GetID(name)
	}); err != nil {
		return fmt.Errorf("特急料金のID解決に失敗しました: %w", err)
	}

	// 特例ルールの設定
	bypassReg := passdomain.NewDefaultBypassRegistry()

	bypassRules, err := bypassReg.ResolveIDs(func(name string) (int, bool) {
		return baseGraph.GetID(name)
	})
	if err != nil {
		return fmt.Errorf("特例ルールのID解決に失敗しました: %w", err)
	}

	// 双方向ルールの重複排除
	rules := makeUniqueBidirectionalRules(bypassRules)

	passPrivateFareReg, err := fareio.NewPrivateFareRegistry()
	if err != nil {
		return fmt.Errorf("定期券用私鉄運賃データの読み込みに失敗しました: %w", err)
	}

	amountCalc := usecase.NewCalculateAmount(
		baseGraph,
		calcs.Registry,
		addonFareReg,
		addonChargeReg,
		calcs.TrainSpecific,
		calcs.SpecificRoute,
		calcs.AdjustedRoute,
		passPrivateFareReg,
	)

	// ICグラフの構築
	icGraph, err := graph.NewIcPassGraph(baseGraph)
	if err != nil {
		return fmt.Errorf("ICグラフの生成に失敗しました: %w", err)
	}

	log.Println("全点対最短経路を事前計算しています...")
	numWorkers := runtime.NumCPU()
	log.Printf("並列ワーカー数: %d", numWorkers)
	// Base & IC の Gisei/Eigyo 最短経路前移行配列および距離を計算
	basePrevGisei := make([][]int, numStations)
	basePrevEigyo := make([][]int, numStations)
	baseDistGisei := make([][]domain.DeciKilo, numStations)
	baseDistEigyo := make([][]domain.DeciKilo, numStations)

	icPrevGisei := make([][]int, numStations)
	icPrevEigyo := make([][]int, numStations)
	icDistGisei := make([][]domain.DeciKilo, numStations)
	icDistEigyo := make([][]domain.DeciKilo, numStations)

	var wg sync.WaitGroup
	sem := make(chan struct{}, numWorkers)
	var completedPaths int32

	for i := 0; i < numStations; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(startID int) {
			defer wg.Done()
			defer func() { <-sem }()

			if len(baseGraph.Edges[startID]) > 0 {
				dG, pG := baseGraph.FindAllShortestPathsGisei(startID)
				dE, pE := baseGraph.FindAllShortestPathsEigyo(startID)
				basePrevGisei[startID] = pG
				basePrevEigyo[startID] = pE
				baseDistGisei[startID] = dG
				baseDistEigyo[startID] = dE
			}

			if len(icGraph.Edges[startID]) > 0 {
				dG, pG := icGraph.FindAllShortestPathsGisei(startID)
				dE, pE := icGraph.FindAllShortestPathsEigyo(startID)
				icPrevGisei[startID] = pG
				icPrevEigyo[startID] = pE
				icDistGisei[startID] = dG
				icDistEigyo[startID] = dE
			}

			current := atomic.AddInt32(&completedPaths, 1)
			if current%50 == 0 || current == int32(numStations) {
				log.Printf("経路計算: %d/%d 駅完了", current, numStations)
			}
		}(i)
	}
	wg.Wait()

	log.Println("運賃マトリクスを事前計算しています（並列処理）...")
	baseFares := make([]int32, 3*numStations*numStations)
	icFares := make([]int32, 3*numStations*numStations)

	months := []int{1, 3, 6}
	var completedFareTasks int32
	totalFareTasks := int32(len(months) * numStations * 2)

	// Base グラフの運賃計算
	var wgFares sync.WaitGroup
	for mIdx, month := range months {
		for i := 0; i < numStations; i++ {
			wgFares.Add(1)
			sem <- struct{}{}
			go func(mIdx, month, startID int) {
				defer wgFares.Done()
				defer func() { <-sem }()

				for endID := 0; endID < numStations; endID++ {
					if startID == endID {
						continue
					}
					if baseGraph.GetGroupID(startID) != baseGraph.GetGroupID(endID) {
						continue
					}

					// 最短経路が求められているかチェック
					if basePrevGisei[startID] == nil || basePrevGisei[startID][endID] == -1 {
						continue
					}

					fareVal := usecase.ComputeCheapestNoSplit(baseGraph, amountCalc, rules, basePrevGisei[startID], basePrevEigyo[startID], startID, endID, month)
					if fareVal > 0 {
						idx := int32(mIdx)*int32(numStations)*int32(numStations) + int32(startID)*int32(numStations) + int32(endID)
						baseFares[idx] = int32(fareVal)
					}
				}

				current := atomic.AddInt32(&completedFareTasks, 1)
				if current%50 == 0 || current == totalFareTasks {
					log.Printf("運賃計算: %d/%d タスク完了", current, totalFareTasks)
				}
			}(mIdx, month, i)
		}
	}
	wgFares.Wait()

	// IC グラフの運賃計算
	for mIdx, month := range months {
		for i := 0; i < numStations; i++ {
			wgFares.Add(1)
			sem <- struct{}{}
			go func(mIdx, month, startID int) {
				defer wgFares.Done()
				defer func() { <-sem }()

				for endID := 0; endID < numStations; endID++ {
					if startID == endID {
						continue
					}
					if icGraph.GetGroupID(startID) != icGraph.GetGroupID(endID) {
						continue
					}

					if icPrevGisei[startID] == nil || icPrevGisei[startID][endID] == -1 {
						continue
					}

					fareVal := usecase.ComputeCheapestNoSplit(icGraph, amountCalc, rules, icPrevGisei[startID], icPrevEigyo[startID], startID, endID, month)
					if fareVal > 0 {
						idx := int32(mIdx)*int32(numStations)*int32(numStations) + int32(startID)*int32(numStations) + int32(endID)
						icFares[idx] = int32(fareVal)
					}
				}

				current := atomic.AddInt32(&completedFareTasks, 1)
				if current%50 == 0 || current == totalFareTasks {
					log.Printf("運賃計算: %d/%d タスク完了", current, totalFareTasks)
				}
			}(mIdx, month, i)
		}
	}
	wgFares.Wait()

	rates, err := amountCalc.MinimumFareRates()
	if err != nil {
		return err
	}
	size := numStations * numStations
	for i, month := range months {
		if rates[i].Amount == 0 {
			return fmt.Errorf("%d箇月の最小キロ単価を算出できません", month)
		}
		if err := validateFareRate(baseGraph, month, rates[i], baseFares[i*size:(i+1)*size], baseDistGisei); err != nil {
			return fmt.Errorf("通常の定期券: %w", err)
		}
		if err := validateFareRate(icGraph, month, rates[i], icFares[i*size:(i+1)*size], icDistGisei); err != nil {
			return fmt.Errorf("IC定期券: %w", err)
		}
	}

	log.Printf("サーバー用バイナリファイルを書き出しています: %s", outputServerBin)
	outServerFile, err := os.Create(outputServerBin)
	if err != nil {
		return fmt.Errorf("出力SERVER_BINファイルの作成に失敗しました: %w", err)
	}
	defer func() {
		if closeErr := outServerFile.Close(); closeErr != nil && runErr == nil {
			runErr = fmt.Errorf("出力SERVER_BINファイルのクローズに失敗しました: %w", closeErr)
		}
	}()

	// Magic: 8 bytes ("SRVRBIN\0" アライメント調整済)
	magic := [8]byte{'S', 'R', 'V', 'R', 'B', 'I', 'N', 0}
	if _, err := outServerFile.Write(magic[:]); err != nil {
		return fmt.Errorf("magicの書き込みに失敗しました: %w", err)
	}

	// NumStations: 4 bytes (int32)
	if err := binary.Write(outServerFile, binary.LittleEndian, int32(numStations)); err != nil {
		return fmt.Errorf("駅数の書き込みに失敗しました: %w", err)
	}

	// Padding: 4 bytes (アライメント調整用)
	padding := [4]byte{0, 0, 0, 0}
	if _, err := outServerFile.Write(padding[:]); err != nil {
		return fmt.Errorf("paddingの書き込みに失敗しました: %w", err)
	}

	// これにより、マジック(8) + 駅数(4) + パディング(4) = 16バイトのオフセットから int32 データが始まるため、
	// 後続の baseFares 等が 8バイト境界アライメントを満たす。

	// BaseFares
	if err := binary.Write(outServerFile, binary.LittleEndian, baseFares); err != nil {
		return fmt.Errorf("BaseFaresの書き込みに失敗しました: %w", err)
	}

	// IcFares
	if err := binary.Write(outServerFile, binary.LittleEndian, icFares); err != nil {
		return fmt.Errorf("IcFaresの書き込みに失敗しました: %w", err)
	}

	// 平坦化した baseDistGisei と icDistGisei の書き出し
	flatSize := numStations * numStations
	flatBaseDistGisei := make([]uint16, flatSize)
	flatIcDistGisei := make([]uint16, flatSize)
	const INF = uint16(65535)

	for i := 0; i < numStations; i++ {
		for j := 0; j < numStations; j++ {
			idx := i*numStations + j
			if baseDistGisei[i] != nil && j < len(baseDistGisei[i]) {
				flatBaseDistGisei[idx] = uint16(baseDistGisei[i][j])
			} else {
				flatBaseDistGisei[idx] = INF
			}
			if icDistGisei[i] != nil && j < len(icDistGisei[i]) {
				flatIcDistGisei[idx] = uint16(icDistGisei[i][j])
			} else {
				flatIcDistGisei[idx] = INF
			}
		}
	}

	if err := binary.Write(outServerFile, binary.LittleEndian, flatBaseDistGisei); err != nil {
		return fmt.Errorf("BaseDistGiseiの書き込みに失敗しました: %w", err)
	}

	if err := binary.Write(outServerFile, binary.LittleEndian, flatIcDistGisei); err != nil {
		return fmt.Errorf("IcDistGiseiの書き込みに失敗しました: %w", err)
	}

	return nil
}

func makeUniqueBidirectionalRules(rules []passdomain.ResolvedBypassRule) []passdomain.ResolvedBypassRule {
	var biRules []passdomain.ResolvedBypassRule
	seen := make(map[string]bool)

	for _, r := range rules {
		fwdKey := fmt.Sprintf("%v|%v", r.ShortcutPath, r.DetourPath)
		if !seen[fwdKey] {
			seen[fwdKey] = true
			biRules = append(biRules, r)
		}

		revShortcut := reverseSlice(r.ShortcutPath)
		revDetour := reverseSlice(r.DetourPath)
		revKey := fmt.Sprintf("%v|%v", revShortcut, revDetour)

		if !seen[revKey] {
			seen[revKey] = true
			biRules = append(biRules, passdomain.ResolvedBypassRule{
				ShortcutPath: revShortcut,
				DetourPath:   revDetour,
			})
		}
	}
	return biRules
}

func reverseSlice(s []int) []int {
	res := make([]int, len(s))
	for i, v := range s {
		res[len(s)-1-i] = v
	}
	return res
}

// 分割候補の絞り込みに使うキロ単価が、どの通し運賃のキロ単価も上回らないことを確かめる。
func validateFareRate(g *graph.RailwayGraph, months int, lower usecase.FareRate, fares []int32, distances [][]domain.DeciKilo) error {
	n := g.NumStations()
	for idx, amount := range fares {
		if amount <= 0 {
			continue
		}
		from, to := idx/n, idx%n
		rate := usecase.FareRate{Amount: int(amount), Distance: distances[from][to]}
		if rate.LessThan(lower) {
			return fmt.Errorf("%s〜%s %d箇月のキロ単価（%d円/%dデシキロ）が探索の下限（%d円/%dデシキロ）を下回ります", g.GetName(from), g.GetName(to), months, rate.Amount, rate.Distance, lower.Amount, lower.Distance)
		}
	}
	return nil
}
