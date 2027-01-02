package data

import (
	"fmt"
	"os"
	"unsafe"
)

var (
	mmapData     []byte
	suburbanData []byte
	mmapFileObj  *os.File
)

// LoadPrecomputedFares は事前計算した乗車券運賃と物理グラフの距離を、
// Linuxではmmap、それ以外ではファイルの一括読み込みで取得します。
func LoadPrecomputedFares(filepath string) ([]int32, []uint16, int32, error) {
	data, file, err := mmapFile(filepath)
	if err != nil {
		return nil, nil, 0, err
	}
	mmapData = data
	mmapFileObj = file

	if len(mmapData) < 16 {
		ClosePrecomputedFares()
		return nil, nil, 0, fmt.Errorf("data: ファイルサイズが小さすぎます")
	}
	if magic := string(mmapData[:8]); magic != "TKSRV2\x00\x00" {
		ClosePrecomputedFares()
		return nil, nil, 0, fmt.Errorf("data: 不正なマジックヘッダーです: %q", magic)
	}

	numStations := *(*int32)(unsafe.Pointer(&mmapData[8]))
	if numStations <= 0 {
		ClosePrecomputedFares()
		return nil, nil, 0, fmt.Errorf("data: 駅数が不正です: %d", numStations)
	}

	flatSize := int(numStations * numStations)
	offsetFares := 16
	offsetDistGisei := offsetFares + flatSize*4
	requiredSize := offsetDistGisei + flatSize*2
	if len(mmapData) < requiredSize {
		ClosePrecomputedFares()
		return nil, nil, 0, fmt.Errorf("data: ファイルサイズが不足しています (期待: %d, 実際: %d)", requiredSize, len(mmapData))
	}

	fares := unsafe.Slice((*int32)(unsafe.Pointer(&mmapData[offsetFares])), flatSize)
	distGisei := unsafe.Slice((*uint16)(unsafe.Pointer(&mmapData[offsetDistGisei])), flatSize)
	suburbanData = mmapData[requiredSize:]
	return fares, distGisei, numStations, nil
}

// SuburbanData はマッピング中の近郊区間表を返す。旧形式では空になる。
func SuburbanData() []byte { return suburbanData }

// ClosePrecomputedFares はマッピングしたデータとファイルを解放します。
func ClosePrecomputedFares() {
	suburbanData = nil
	if mmapData != nil {
		_ = munmapFile(mmapData)
		mmapData = nil
	}
	if mmapFileObj != nil {
		_ = mmapFileObj.Close()
		mmapFileObj = nil
	}
}
