// 创建 internal/api/range_test.go

package api

import (
	"testing"
)

func TestParseRangeHeader(t *testing.T) {
	tests := []struct {
		name        string
		rangeHeader string
		fileSize    int64
		wantStart   int64
		wantEnd     int64
		wantErr     bool
	}{
		{
			name:        "固定范围",
			rangeHeader: "bytes=0-999",
			fileSize:    10000,
			wantStart:   0,
			wantEnd:     999,
			wantErr:     false,
		},
		{
			name:        "从某位置到末尾",
			rangeHeader: "bytes=1000-",
			fileSize:    10000,
			wantStart:   1000,
			wantEnd:     9999,
			wantErr:     false,
		},
		{
			name:        "最后 N 字节",
			rangeHeader: "bytes=-500",
			fileSize:    10000,
			wantStart:   9500,
			wantEnd:     9999,
			wantErr:     false,
		},
		{
			name:        "最后 N 字节（超过文件大小）",
			rangeHeader: "bytes=-20000",
			fileSize:    10000,
			wantStart:   0,
			wantEnd:     9999,
			wantErr:     false,
		},
		{
			name:        "结束位置超出",
			rangeHeader: "bytes=0-20000",
			fileSize:    10000,
			wantStart:   0,
			wantEnd:     9999, // 自动调整
			wantErr:     false,
		},
		{
			name:        "无效格式（缺少 bytes=)",
			rangeHeader: "0-999",
			fileSize:    10000,
			wantErr:     true,
		},
		{
			name:        "起始位置超出",
			rangeHeader: "bytes=20000-",
			fileSize:    10000,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ranges, err := parseRangeHeader(tt.rangeHeader, tt.fileSize)

			if tt.wantErr {
				if err == nil {
					t.Errorf("期望错误，但成功了")
				}
				return
			}

			if err != nil {
				t.Errorf("不期望错误，但失败了: %v", err)
				return
			}

			if len(ranges) != 1 {
				t.Errorf("期望 1 个范围，得到 %d 个", len(ranges))
				return
			}

			if ranges[0].Start != tt.wantStart {
				t.Errorf("Start = %d, 期望 %d", ranges[0].Start, tt.wantStart)
			}

			if ranges[0].End != tt.wantEnd {
				t.Errorf("End = %d, 期望 %d", ranges[0].End, tt.wantEnd)
			}
		})
	}
}
