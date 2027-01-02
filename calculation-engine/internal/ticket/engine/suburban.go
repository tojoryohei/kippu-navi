// Package engine は事前計算と実行時に同じ運賃規則を組み立てる。
package engine

import (
	"calculation-engine/internal/graphdata"
	"calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/fare"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/fareio"
	"calculation-engine/internal/ticket/infra/graphio"
	"calculation-engine/internal/ticket/usecase"
	"fmt"
	"io"
)

func pathMatcher(g graph.Graph, fares []domain.PathAndFare) (*fare.PathMatcher, error) {
	m := fare.NewPathMatcher()
	for _, f := range fares {
		ids := make([]int, 0, len(f.Path))
		for _, name := range f.Path {
			id, ok := g.GetID(name)
			if !ok {
				break
			}
			ids = append(ids, id)
		}
		if len(ids) == len(f.Path) {
			if err := m.Insert(ids, f.Fare); err != nil {
				return nil, fmt.Errorf("運賃の登録に失敗しました (経路: %v): %w", f.Path, err)
			}
		}
	}
	return m, nil
}

// NewEvaluator は近郊区間の候補を特例適用後の大人無割引額で比較する。
func NewEvaluator(g *graph.RailwayGraph, zones *graphio.SpecialZoneRegistry, year uint16) (*usecase.TicketSegmentEvaluator, *usecase.SuburbanAreaCorrector, error) {
	routes, registry, newFare, newTrain := graphdata.GetZoneRoutesReader, fareio.NewRegistry, fare.NewRegistry, fare.NewTrainSpecificSectionCalculator
	if year == 2028 {
		routes, registry, newFare, newTrain = graphdata.GetZoneRoutes2028Reader, fareio.New2028Registry, fare.New2028Registry, fare.New2028TrainSpecificSectionCalculator
	}
	raw, err := io.ReadAll(routes())
	if err != nil {
		return nil, nil, err
	}
	zr, err := domain.LoadZoneRoutesFromBytes(raw)
	if err != nil {
		return nil, nil, err
	}
	for _, z := range zones.Zones {
		g.GetOrAddID(z.Name)
	}
	for _, name := range zr.ZoneNames() {
		g.GetOrAddID(name)
	}
	r, err := registry()
	if err != nil {
		return nil, nil, err
	}
	specific, err := pathMatcher(g, r.GetSpecificFares())
	if err != nil {
		return nil, nil, err
	}
	adjusted, err := pathMatcher(g, r.GetAdjustedFares())
	if err != nil {
		return nil, nil, err
	}
	addons := fare.NewAddonRegistry()
	addons.Register("南千歳", "新千歳空港", 20)
	addons.Register("日根野", "りんくうタウン", 160)
	addons.Register("りんくうタウン", "関西空港", 170)
	addons.Register("日根野", "関西空港", 220)
	addons.Register("児島", "宇多津", 110)
	addons.Register("田吉", "宮崎空港", 130)
	if err := addons.ResolveIDs(g.GetID); err != nil {
		return nil, nil, err
	}
	private, err := fareio.NewPrivateFareRegistry()
	if err != nil {
		return nil, nil, err
	}
	calc := usecase.NewCalculateAmount(g, newFare(), addons, newTrain(), specific, adjusted, private, zr)
	applier := usecase.NewSpecialZoneApplier(g, zones)
	newEvaluator, newCorrector := usecase.NewTicketSegmentEvaluator, usecase.NewSuburbanAreaCorrector
	if year == 2028 {
		calc.Enable2028()
		applier.UnifyOsakaCityRules()
		newEvaluator, newCorrector = usecase.New2028TicketSegmentEvaluator, usecase.New2028SuburbanAreaCorrector
	}
	evaluator := newEvaluator(calc, applier, usecase.NewPostZoneCleanupCorrector(), zones, g)
	corrector := newCorrector(func(path []int) (int, error) {
		res, _, err := evaluator.ExecuteWithMode(path, "normal")
		if err != nil {
			return 0, err
		}
		return res.TotalAmount(), nil
	})
	return evaluator, corrector, nil
}
