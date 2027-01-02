package usecase

import (
	"calculation-engine/internal/ticket/graph"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
)

// 駅の並びが異なる表を使わない。仮想駅は索引に含めない。
func (t *SuburbanTable) stationChecksum(g graph.Graph) uint32 {
	h := crc32.NewIEEE()
	for area, a := range t.areas {
		for _, id := range a.stations {
			_, _ = fmt.Fprintf(h, "%d/%d/%s\n", area, id, g.GetName(id))
		}
	}
	return h.Sum32()
}

// 年版間の差分には駅の並びだけを使うが、読み込みには辺を含むグラフの一致が必要。
// 物理辺と運賃計算用の仮想辺の境界、同距離時の選択に関わる辺の順序も区別する。
// WASMに配信しない路線名と、辺を持たない表示専用の駅は含めない。
func suburbanGraphChecksum(full, physical graph.Graph) uint32 {
	h := crc32.NewIEEE()
	var buf []byte
	for id := 0; id < full.NumStations(); id++ {
		edges := full.GetEdges(id)
		if len(edges) == 0 {
			continue
		}
		buf = buf[:0]
		add := func(v int) { buf = binary.LittleEndian.AppendUint32(buf, uint32(v)) }
		name := full.GetName(id)
		add(id)
		add(len(name))
		buf = append(buf, name...)
		add(len(physical.GetEdges(id)))
		add(len(edges))
		for _, e := range edges {
			add(e.ToID)
			add(int(e.EigyoKilo))
			add(int(e.GiseiKilo))
			add(int(e.Company))
			add(int(e.SuburbanArea))
			for _, flag := range [...]bool{e.IsLocal, e.IsTrainSpecificSection, e.IsBarrierFreeSection, e.IsBoldLineArea} {
				if flag {
					buf = append(buf, 1)
				} else {
					buf = append(buf, 0)
				}
			}
		}
		h.Write(buf)
	}
	return h.Sum32()
}

// Write はサーバー用に3項目をそのまま保存する。
func (t *SuburbanTable) Write(w io.Writer, year uint16) error {
	return t.write(w, year, "SUB3", nil)
}

// WriteDelta は配信用に同じ列の直前の値との差分を送る。前の年版と
// 駅の並びが同じなら、代わりに同じ駅対の年版間の差分を送る。
func (t *SuburbanTable) WriteDelta(w io.Writer, year uint16, base *SuburbanTable) error {
	if base != nil && base.stationCRC == t.stationCRC && len(base.values) == len(t.values) {
		return t.write(w, year, "SUY3", base)
	}
	return t.write(w, year, "SUD3", nil)
}

var suburbanColumns = [...]func(*suburbanFare) *uint16{
	func(v *suburbanFare) *uint16 { return &v.fare },
	func(v *suburbanFare) *uint16 { return &v.eigyo },
	func(v *suburbanFare) *uint16 { return &v.gisei },
}

type suburbanHeader struct {
	Magic    [4]byte
	Year     uint16
	GraphCRC uint32
}

func (t *SuburbanTable) write(w io.Writer, year uint16, format string, base *SuburbanTable) error {
	header := suburbanHeader{[4]byte([]byte(format)), year, t.graphCRC}
	sum := crc32.NewIEEE()
	out := io.MultiWriter(w, sum)
	if err := binary.Write(out, binary.LittleEndian, header); err != nil {
		return err
	}
	buf := make([]byte, 2*len(t.values))
	for _, col := range suburbanColumns {
		var prev uint16
		for i := range t.values {
			x := *col(&t.values[i])
			if base != nil {
				prev = *col(&base.values[i])
			}
			// uint16 の加減算は負の差も含めて 2^16 を法として復元できる。
			binary.LittleEndian.PutUint16(buf[2*i:], x-prev)
			if format == "SUD3" {
				prev = x
			}
		}
		if _, err := out.Write(buf); err != nil {
			return err
		}
	}
	return binary.Write(w, binary.LittleEndian, sum.Sum32())
}

// ReadSuburbanTable は1年版ずつ復元する。作業領域は1列分だけ使い回す。
func ReadSuburbanTable(r io.Reader, g *graph.RailwayGraph, year uint16, base *SuburbanTable) (*SuburbanTable, error) {
	t := newSuburbanTable(g)
	sum := crc32.NewIEEE()
	in := io.TeeReader(r, sum)
	var header suburbanHeader
	if err := binary.Read(in, binary.LittleEndian, &header); err != nil {
		return nil, err
	}
	format := string(header.Magic[:])
	switch format {
	case "SUB3", "SUD3":
		base = nil
	case "SUY3":
		if base == nil || base.stationCRC != t.stationCRC || len(base.values) != len(t.values) {
			return nil, fmt.Errorf("近郊区間表の基準年版が一致しません")
		}
	default:
		return nil, fmt.Errorf("近郊区間表の形式が不正です")
	}
	if header.Year != year || header.GraphCRC != t.graphCRC {
		return nil, fmt.Errorf("%d年版近郊区間のヘッダーが不正です", year)
	}
	buf := make([]byte, 2*len(t.values))
	for _, col := range suburbanColumns {
		if _, err := io.ReadFull(in, buf); err != nil {
			return nil, err
		}
		var prev uint16
		for i := range t.values {
			if base != nil {
				prev = *col(&base.values[i])
			}
			value := binary.LittleEndian.Uint16(buf[2*i:]) + prev
			*col(&t.values[i]) = value
			if format == "SUD3" {
				prev = value
			}
		}
	}
	var want uint32
	if err := binary.Read(r, binary.LittleEndian, &want); err != nil {
		return nil, err
	}
	if sum.Sum32() != want {
		return nil, fmt.Errorf("%d年版近郊区間のデータが破損しています", year)
	}
	return t, nil
}
