package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"calculation-engine/internal/graphdata"
	passdata "calculation-engine/internal/pass/data"
	passdomain "calculation-engine/internal/pass/domain"
	passfare "calculation-engine/internal/pass/fare"
	passgraph "calculation-engine/internal/pass/graph"
	passhandler "calculation-engine/internal/pass/handler"
	passfareio "calculation-engine/internal/pass/infra/fareio"
	passgraphio "calculation-engine/internal/pass/infra/graphio"
	passopt "calculation-engine/internal/pass/optimizer"
	passusecase "calculation-engine/internal/pass/usecase"
	ticketdata "calculation-engine/internal/ticket/data"
	ticketdomain "calculation-engine/internal/ticket/domain"
	ticketfare "calculation-engine/internal/ticket/fare"
	tickethandler "calculation-engine/internal/ticket/handler"
	ticketfareio "calculation-engine/internal/ticket/infra/fareio"
	ticketgraphio "calculation-engine/internal/ticket/infra/graphio"
	ticketusecase "calculation-engine/internal/ticket/usecase"
	"io"
)

const (
	// shutdownTimeout はgraceful shutdownの最大待機時間です
	shutdownTimeout = 10 * time.Second
	// defaultPrecomputedDataDir はサーバー専用の事前計算データの既定配置です。
	defaultPrecomputedDataDir = "./data/precomputed"
)

var localDevelopmentOrigins = map[string]struct{}{
	"http://localhost:3000": {},
	"http://127.0.0.1:3000": {},
}

func allowLocalDevelopmentCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if _, allowed := localDevelopmentOrigins[origin]; allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Request-ID")
			w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
			w.Header().Add("Vary", "Origin")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusRecorder) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.status = status
	w.wroteHeader = true
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Write(body []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func observeRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()
		requestID := r.Header.Get("X-Request-ID")
		if requestID != "" {
			w.Header().Set("X-Request-ID", requestID)
		}
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			if recovered := recover(); recovered != nil {
				if !recorder.wroteHeader {
					http.Error(recorder, "サーバー内部でエラーが発生しました", http.StatusInternalServerError)
				}
				slog.Error("APIでパニックが発生しました", "request_id", requestID, "path", r.URL.Path)
			}
			slog.Info("APIリクエスト", "request_id", requestID, "path", r.URL.Path, "method", r.Method, "status", recorder.status, "elapsed_ms", time.Since(startedAt).Milliseconds())
		}()
		next.ServeHTTP(recorder, r)
	})
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("起動時に致命的なエラーが発生しました", "error", err)
		os.Exit(1)
	}
}

func run() error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // デフォルト値
	}
	listenAddr := ":" + port
	precomputedDataDir := os.Getenv("PRECOMPUTED_DATA_DIR")
	if precomputedDataDir == "" {
		precomputedDataDir = defaultPrecomputedDataDir
	}

	// グラフの初期化
	loader := &passgraphio.JSONLoader{}
	g, loadErr := loader.Load(passdata.GetEdgesReader())
	if loadErr != nil {
		return fmt.Errorf("JSONの読み込みに失敗しました: %w", loadErr)
	}

	// 乗車券グラフの初期化
	ticketLoader := &ticketgraphio.JSONLoader{}
	ticketSearchGraph, ticketFullGraph, err := ticketLoader.LoadSeparatedGraphs(
		[]io.Reader{graphdata.GetEdgesReader()},
		graphdata.GetFareGraphEdgeReaders(),
	)
	if err != nil {
		return fmt.Errorf("乗車券グラフのロードに失敗しました: %w", err)
	}

	// 定期券の運賃計算レジストリの初期化
	passCalcs, err := passfareio.NewCalculators(g)
	if err != nil {
		return fmt.Errorf("運賃計算機の初期化に失敗しました: %w", err)
	}

	// 定期券の特定区間加算運賃の設定
	passAddonFareReg := passfare.NewAddonRegistry()
	passAddonFareReg.Register("南千歳", "新千歳空港", passdomain.PassPrice{OneMonth: 660, ThreeMonth: 1880, SixMonth: 3180})
	passAddonFareReg.Register("日根野", "りんくうタウン", passdomain.PassPrice{OneMonth: 4690, ThreeMonth: 13320, SixMonth: 22440})
	passAddonFareReg.Register("日根野", "関西空港", passdomain.PassPrice{OneMonth: 6640, ThreeMonth: 18900, SixMonth: 31820})
	passAddonFareReg.Register("りんくうタウン", "関西空港", passdomain.PassPrice{OneMonth: 5010, ThreeMonth: 14250, SixMonth: 24000})
	passAddonFareReg.Register("児島", "宇多津", passdomain.PassPrice{OneMonth: 1610, ThreeMonth: 4600, SixMonth: 8170})
	passAddonFareReg.Register("田吉", "宮崎空港", passdomain.PassPrice{OneMonth: 3840, ThreeMonth: 10960, SixMonth: 18680})

	// IDを解決
	if err := passAddonFareReg.ResolveIDs(func(name string) (int, bool) {
		return g.GetID(name)
	}); err != nil {
		return fmt.Errorf("加算運賃のID解決に失敗しました: %w", err)
	}

	// 特急料金の設定
	passAddonChargeReg := passfare.NewAddonRegistry()
	passAddonChargeReg.Register("博多", "博多南", passdomain.PassPrice{OneMonth: 4680, ThreeMonth: 13340, SixMonth: 25270})

	// IDを解決
	if err := passAddonChargeReg.ResolveIDs(func(name string) (int, bool) {
		return g.GetID(name)
	}); err != nil {
		return fmt.Errorf("特急料金のID解決に失敗しました: %w", err)
	}

	// 旅客営業規則 第69条 特例区間の設定
	passBypassReg := passdomain.NewDefaultBypassRegistry()
	// (5) 東京以遠（品川、有楽町又は神田方面）の各駅と、蘇我以遠（鎌取又は浜野方面）の各駅との相互間
	// 旅客営業規則上は補正する必要がありますが、営業キロが等しく実際の定期券でも補正が行われていないため、特例区間として定義しません。

	// IDを解決
	passBypassRules, err := passBypassReg.ResolveIDs(func(name string) (int, bool) {
		return g.GetID(name)
	})
	if err != nil {
		return fmt.Errorf("特例ルールのID解決に失敗しました: %w", err)
	}

	passPrivateFareReg, err := passfareio.NewPrivateFareRegistry()
	if err != nil {
		return fmt.Errorf("定期券用私鉄運賃データの読み込みに失敗しました: %w", err)
	}

	passAmountCalc := passusecase.NewCalculateAmount(
		g,
		passCalcs.Registry,
		passAddonFareReg,
		passAddonChargeReg,
		passCalcs.TrainSpecific,
		passCalcs.SpecificRoute,
		passCalcs.AdjustedRoute,
		passPrivateFareReg,
	)

	passOptimizer := passopt.NewDPOptimizer(passAmountCalc)
	passSplitUseCase := passusecase.NewFindOptimalSplit(passOptimizer, passAmountCalc)

	icGraph, err := passgraph.NewIcPassGraph(g)
	if err != nil {
		return fmt.Errorf("ICグラフの生成に失敗しました: %w", err)
	}
	passSearchFactory, icPassSearchFactory := newPassSearchFactories(
		filepath.Join(precomputedDataDir, "pass.bin"), g, icGraph, passSplitUseCase, passBypassRules,
	)
	defer passdata.ClosePrecomputedFares()

	// 乗車券用コンポーネント初期化
	zoneRoutesBytes, err := io.ReadAll(graphdata.GetZoneRoutesReader())
	if err != nil {
		return fmt.Errorf("乗車券の特例ゾーンルート読み込みに失敗しました: %w", err)
	}
	ticketZoneRoutes, err := ticketdomain.LoadZoneRoutesFromBytes(zoneRoutesBytes)
	if err != nil {
		return fmt.Errorf("乗車券の特例ゾーンルートロードに失敗しました: %w", err)
	}

	arBytes, err := io.ReadAll(graphdata.GetArticle70RoutesReader())
	if err != nil {
		return fmt.Errorf("article70Routesの読み込みに失敗しました: %w", err)
	}
	ticketArticle70Routes, err := ticketdomain.LoadArticle70RoutesFromBytes(arBytes)
	if err != nil {
		return fmt.Errorf("article70Routesのパースに失敗しました: %w", err)
	}

	ticketZoneReg, err := ticketgraphio.LoadSpecialZones()
	if err != nil {
		return fmt.Errorf("乗車券の特例ゾーンロードに失敗しました: %w", err)
	}

	for _, z := range ticketZoneReg.Zones {
		ticketFullGraph.GetOrAddID(z.Name)
	}
	for _, zoneName := range ticketZoneRoutes.ZoneNames() {
		ticketFullGraph.GetOrAddID(zoneName)
	}
	// 特例駅の追加後に連結成分を確定する。探索用グラフと運賃計算用グラフは
	// 駅名マッピングを共有する一方、連結成分IDはそれぞれ保持するため両方を検証する。
	if err := ticketSearchGraph.Validate(); err != nil {
		return fmt.Errorf("乗車券探索グラフの検証に失敗しました: %w", err)
	}
	if err := ticketFullGraph.Validate(); err != nil {
		return fmt.Errorf("乗車券運賃計算グラフの検証に失敗しました: %w", err)
	}

	ticketFareReg := ticketfare.NewRegistry()
	ticketFareioReg, err := ticketfareio.NewRegistry()
	if err != nil {
		return fmt.Errorf("乗車券の運賃データのロードに失敗しました: %w", err)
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
				panic(fmt.Sprintf("特定運賃の登録に失敗しました (経路: %v): %v", f.Path, err))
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
				panic(fmt.Sprintf("調整運賃の登録に失敗しました (経路: %v): %v", f.Path, err))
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
		return fmt.Errorf("乗車券の加算運賃ID解決に失敗しました: %w", err)
	}

	ticketPrivateFareReg, err := ticketfareio.NewPrivateFareRegistry()
	if err != nil {
		return fmt.Errorf("私鉄運賃データの読み込みに失敗しました: %w", err)
	}

	ticketTrainSpecificCalc := ticketfare.NewTrainSpecificSectionCalculator()

	ticketAmountCalc := ticketusecase.NewCalculateAmount(
		ticketFullGraph,
		ticketFareReg,
		ticketAddonFareReg,
		ticketTrainSpecificCalc,
		ticketSpecificMatcher,
		ticketAdjustedMatcher,
		ticketPrivateFareReg,
		ticketZoneRoutes,
	)

	ticketApplier := ticketusecase.NewSpecialZoneApplier(ticketFullGraph, ticketZoneReg)
	ticketSegmentEvaluator := ticketusecase.NewTicketSegmentEvaluator(
		ticketAmountCalc,
		ticketApplier,
		ticketusecase.NewPostZoneCleanupCorrector(),
		ticketZoneReg,
		ticketFullGraph,
	)

	// 経路補正候補を、運賃特例適用後の通常モードの運賃で比較する。
	// Correctorには物理経路だけを返すため、評価器が返す変換後経路は破棄する。
	fareEval := func(path []int) (int, error) {
		res, _, err := ticketSegmentEvaluator.ExecuteWithMode(path, 0, "normal")
		if err != nil {
			return 0, err
		}
		return res.TotalAmount(), nil
	}

	ticketCorrector := ticketusecase.NewPipelineCorrector(
		ticketusecase.NewSuburbanAreaCorrector(fareEval),
		ticketusecase.NewShinkansenOverlapCorrector(),
		ticketusecase.NewRule43_2Corrector(),
		ticketusecase.NewRule69Corrector(),
		ticketusecase.NewRule157Corrector(),
		ticketusecase.NewArticle70Corrector(ticketArticle70Routes),
	)

	ticketExtensions, err := ticketusecase.NewRouteExtensionMatcherIDs(ticketfareio.GetGeneratedRouteExtensions(), ticketFullGraph)
	if err != nil {
		return err
	}
	ticketSegmentEvaluator.SetSplitCorrector(ticketCorrector, ticketExtensions)

	ticketSearchUseCase := ticketusecase.NewSearchOptimalSplit(ticketSearchGraph, ticketSegmentEvaluator, ticketZoneReg)
	ticketSearchUseCase.EnableFareBounds()

	ticketFares, _, numTicketStations, err := ticketdata.LoadPrecomputedFares(filepath.Join(precomputedDataDir, "ticket.bin"))
	if err != nil {
		slog.Error("乗車券の事前計算運賃を読み込めませんでした", "error", err)
		// 失敗しても起動できるようにする（データが存在しない初期時などのため）
	} else if int32(ticketFullGraph.NumStations()) != numTicketStations {
		slog.Error("乗車券の事前計算データの駅数が一致しません", "graph_stations", ticketFullGraph.NumStations(), "precomputed_stations", numTicketStations)
	} else {
		ticketSearchUseCase.SetPrecomputedFares(ticketFares)
	}

	ticketSplitHandler := tickethandler.NewSplit(ticketSearchGraph, ticketSearchUseCase)

	passSplitHandler := passhandler.NewSplitWithSearchFactory(g, passSearchFactory)
	icPassSplitHandler := passhandler.NewSplitWithSearchFactory(icGraph, icPassSearchFactory)
	mux := newAPIMux(passSplitHandler.HandleCalculate, icPassSplitHandler.HandleCalculate, ticketSplitHandler.HandleCalculate)

	server := &http.Server{
		Addr:         listenAddr,
		Handler:      observeRequests(deploymentIdentity(allowLocalDevelopmentCORS(mux), os.Getenv("DEPLOY_ENVIRONMENT"), deploymentCommit)),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// シグナルを受け取ったら graceful shutdown するためのコンテキスト
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// サーバーをgoroutineで起動
	errChan := make(chan error, 1)
	go func() {
		slog.Info("運賃計算エンジンを起動しました", "address", server.Addr)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
	}()

	// SIGINT / SIGTERM またはサーバーエラーを待機
	select {
	case err := <-errChan:
		return fmt.Errorf("サーバーが異常終了しました: %w", err)
	case <-ctx.Done():
		slog.Info("終了シグナルを受信しました")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("正常終了処理に失敗しました: %w", err)
	}

	slog.Info("運賃計算エンジンを停止しました")
	return nil
}

// newAPIMux はサーバーで提供する分割検索APIを登録します。
func newAPIMux(splitPass, splitIcPass, splitTicket http.HandlerFunc) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/split/auto/pass", splitPass)
	mux.HandleFunc("/api/split/auto/ic-pass", splitIcPass)
	mux.HandleFunc("/api/split/auto/ticket", splitTicket)
	return mux
}

// newPassSearchFactories は有効な事前計算表を優先し、利用できなければリクエスト単位で計算します。
func newPassSearchFactories(
	path string,
	g, icGraph *passgraph.RailwayGraph,
	split *passusecase.FindOptimalSplit,
	rules []passdomain.ResolvedBypassRule,
) (func() *passusecase.SearchOptimalSplit, func() *passusecase.SearchOptimalSplit) {
	baseFares, icFares, baseDist, icDist, n, err := passdata.LoadPrecomputedFares(path)
	if err != nil {
		slog.Error("定期券の事前計算運賃を読み込めないため、都度計算を使用します", "error", err)
	} else if int32(g.NumStations()) != n {
		slog.Error("定期券の事前計算データの駅数が一致しないため、都度計算を使用します", "graph_stations", g.NumStations(), "precomputed_stations", n)
		passdata.ClosePrecomputedFares()
	} else {
		g.DistGisei = baseDist
		icGraph.DistGisei = icDist
		baseSearch := passusecase.NewSearchOptimalSplit(g, split, rules, 0, baseFares, n)
		icSearch := passusecase.NewSearchOptimalSplit(icGraph, split, rules, 2, icFares, n)
		return func() *passusecase.SearchOptimalSplit { return baseSearch },
			func() *passusecase.SearchOptimalSplit { return icSearch }
	}
	return func() *passusecase.SearchOptimalSplit {
			return passusecase.NewOnDemandSearch(g, split, rules, 0)
		}, func() *passusecase.SearchOptimalSplit {
			return passusecase.NewOnDemandSearch(icGraph, split, rules, 2)
		}
}
