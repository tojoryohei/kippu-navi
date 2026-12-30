package graph

import "errors"

var (
	// ErrNoCandidatePaths は、候補となる経路が一つも見つからない場合のエラーです。
	ErrNoCandidatePaths = errors.New("候補経路が見つかりませんでした")

	// ErrInvalidGraph は、グラフの内部状態が不正な場合のエラーです。
	ErrInvalidGraph = errors.New("グラフの内部状態が不正です（空またはnil）")
)
