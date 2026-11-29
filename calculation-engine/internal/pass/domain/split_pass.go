package domain

import basedomain "calculation-engine/internal/domain"

// SplitPassRequest は分割定期券計算のリクエストペイロードです
type SplitPassRequest struct {
	OriginID      string
	DestinationID string
}

// SplitPassResponse は分割定期券計算の結果です
type SplitPassResponse struct {
	TotalCost int
	Path      []basedomain.Station // 順番に並んだ駅のIDと名前
}
