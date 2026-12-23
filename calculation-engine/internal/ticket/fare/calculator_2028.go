package fare

import "calculation-engine/internal/domain"

// New2028Registry は2028年版の運賃計算器を登録した Registry を作成します。
func New2028Registry() *Registry {
	r := &Registry{
		calcs: make(map[domain.CompanyID]Calculator),
	}
	r.Register(domain.JRHokkaido, &hokkaidoCalculator{})
	r.Register(domain.JREast, &eastCalculator{})
	r.Register(domain.JRCentral, &standardCalculator{})
	r.Register(domain.JRWest, &west2028Calculator{})
	r.Register(domain.JRShikoku, &shikokuCalculator{})
	r.Register(domain.JRKyushu, &kyushuCalculator{})
	return r
}
