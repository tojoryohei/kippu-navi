package graphdata

import (
	"bytes"
	_ "embed"
	"io"
)

//go:embed edges.json
var edgesJSON []byte

//go:embed edges-2028.json
var edges2028JSON []byte

//go:embed printings.json
var printingsJSON []byte

//go:embed private_via.json
var privateViaJSON []byte

func GetPrivateViaReader() *bytes.Reader {
	return bytes.NewReader(privateViaJSON)
}

//go:embed shinkansen_edges.json
var shinkansenEdgesJSON []byte

//go:embed shinkansen_edges-2028.json
var shinkansenEdges2028JSON []byte

//go:embed connecting_edges.json
var connectingEdgesJSON []byte

//go:embed special_zones.json
var specialZonesJSON []byte

//go:embed zone_routes.json
var zoneRoutesJSON []byte

//go:embed zone_routes-2028.json
var zoneRoutes2028JSON []byte

// GetEdgesReader はグラフデータ(edges.json)のReaderを返すゲッターメソッドです。
func GetEdgesReader() *bytes.Reader {
	return bytes.NewReader(edgesJSON)
}

// GetEdges2028Reader は2028年版のグラフデータ(edges-2028.json)のReaderを返します。
func GetEdges2028Reader() *bytes.Reader {
	return bytes.NewReader(edges2028JSON)
}

// GetPrintingsReader はカナコードから経由印字への対応表を返します。
func GetPrintingsReader() *bytes.Reader {
	return bytes.NewReader(printingsJSON)
}

// GetShinkansenEdgesReader は新幹線の運賃計算用エッジデータ(shinkansen_edges.json)のReaderを返します。
func GetShinkansenEdgesReader() *bytes.Reader {
	return bytes.NewReader(shinkansenEdgesJSON)
}

// GetShinkansenEdges2028Reader は2028年版の新幹線エッジデータ(shinkansen_edges-2028.json)のReaderを返します。
func GetShinkansenEdges2028Reader() *bytes.Reader {
	return bytes.NewReader(shinkansenEdges2028JSON)
}

// GetConnectingEdgesReader は連絡会社線・私鉄の運賃計算用エッジデータ(connecting_edges.json)のReaderを返します。
func GetConnectingEdgesReader() *bytes.Reader {
	return bytes.NewReader(connectingEdgesJSON)
}

// GetFareGraphEdgeReaders は運賃計算用フルグラフへ追加するエッジを、元データと同じ順序で返します。
func GetFareGraphEdgeReaders() []io.Reader {
	return []io.Reader{GetShinkansenEdgesReader(), GetConnectingEdgesReader()}
}

// GetFareGraphEdgeReaders2028 は2028年版の運賃計算用フルグラフへ追加するエッジを返します。
func GetFareGraphEdgeReaders2028() []io.Reader {
	return []io.Reader{GetShinkansenEdges2028Reader(), GetConnectingEdgesReader()}
}

// GetSpecialZonesReader は特定都区市内データ(special_zones.json)のReaderを返すゲッターメソッドです。
func GetSpecialZonesReader() *bytes.Reader {
	return bytes.NewReader(specialZonesJSON)
}

// GetZoneRoutesReader は特定都区市内などのルートデータ(zone_routes.json)のReaderを返すゲッターメソッドです。
func GetZoneRoutesReader() *bytes.Reader {
	return bytes.NewReader(zoneRoutesJSON)
}

// GetZoneRoutes2028Reader は2028年版の特定都区市内ルートデータ(zone_routes-2028.json)のReaderを返します。
func GetZoneRoutes2028Reader() *bytes.Reader {
	return bytes.NewReader(zoneRoutes2028JSON)
}

//go:embed article70_routes.json
var article70RoutesJSON []byte

//go:embed article70_kana.json
var article70KanaJSON []byte

// GetArticle70RoutesReader は70条特例のルートデータ(article70_routes.json)のReaderを返すゲッターメソッドです。
func GetArticle70RoutesReader() *bytes.Reader {
	return bytes.NewReader(article70RoutesJSON)
}

// GetArticle70KanaReader は太線駅間の印字用カナコードを返します。
func GetArticle70KanaReader() *bytes.Reader {
	return bytes.NewReader(article70KanaJSON)
}
