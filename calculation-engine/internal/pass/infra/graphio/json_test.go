package graphio_test

import (
	"calculation-engine/internal/pass/infra/graphio"
	"strings"
	"testing"
)

func TestJSONLoader_Load(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name: "正常系",
			input: `[
				{
					"station0": "東京",
					"station1": "神田",
					"eigyoKilo": 13,
					"giseiKilo": 13,
					"isLocal": false,
					"company": 1,
					"isTrainSpecificSection": true,
					"isBarrierFreeSection": true
				}
			]`,
			wantErr: false,
		},
		{
			name:    "エッジデータが空",
			input:   `[]`,
			wantErr: true,
		},
		{
			name:    "JSONデータの末尾に予期せぬデータが含まれる",
			input:   `[] { "extra": 1 }`,
			wantErr: true,
		},
		{
			name: "未知のフィールドが含まれる",
			input: `[
				{
					"station0": "東京",
					"station1": "神田",
					"unknown": "field"
				}
			]`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.input)

			loader := &graphio.JSONLoader{}
			got, err := loader.Load(reader)

			if (err != nil) != tt.wantErr {
				t.Errorf("Load() エラー = %v, 期待されるエラー発生 = %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && got == nil {
				t.Error("Load() 成功したはずですが、結果が nil です")
			}
		})
	}
}
