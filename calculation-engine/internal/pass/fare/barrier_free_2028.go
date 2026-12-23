package fare

import (
	"calculation-engine/internal/domain"
	"fmt"
)

// CalculateTrainSpecificSectionAddon2028 は2028年版の電車特定区間加算運賃を返します。
// 1ヶ月: 280円、3ヶ月: 790円、6ヶ月: 1510円
func CalculateTrainSpecificSectionAddon2028(months int) (int, error) {
	switch months {
	case 1:
		return 280, nil
	case 3:
		return 790, nil
	case 6:
		return 1510, nil
	default:
		return 0, fmt.Errorf("CalculateTrainSpecificSectionAddon2028: %w", domain.ErrInvalidMonths)
	}
}
