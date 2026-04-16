package api

import (
	"fmt"
	"strconv"
	"strings"
)

// httpRange 表示一个字节范围
type httpRange struct {
	Start int64 // 起始位置（包含）
	End   int64 // 结束位置（包含）
}

// parseRangeHeader 解析 HTTP Range 头
// 参数:
//
//	rangeHeader: Range 头的值，如 "bytes=0-999"
//	size: 文件总大小
//
// 返回:
//
//	[]httpRange: 范围列表（我们只支持单个范围）
//	error: 解析错误
func parseRangeHeader(rangeHeader string, size int64) ([]httpRange, error) {
	// 1. 验证格式：必须以 "bytes=" 开头
	if !strings.HasPrefix(rangeHeader, "bytes=") {
		return nil, fmt.Errorf("invalid range format: must start with 'bytes='")
	}

	// 2. 去掉 "bytes=" 前缀
	rangeStr := strings.TrimPrefix(rangeHeader, "bytes=")
	// 例如: "0-999" 或 "1000-" 或 "-500"

	// 3. 分割多个范围（用逗号分隔）
	// 注意：虽然 HTTP 标准支持多范围，但我们只实现单范围
	rangeParts := strings.Split(rangeStr, ",")

	var ranges []httpRange

	for _, part := range rangeParts {
		// 去除空格
		part = strings.TrimSpace(part)

		// 4. 找到连字符位置
		hyphenIndex := strings.Index(part, "-")
		if hyphenIndex < 0 {
			return nil, fmt.Errorf("invalid range format: missing '-'")
		}

		// 5. 分割 start 和 end
		startStr := part[:hyphenIndex] // 连字符前面
		endStr := part[hyphenIndex+1:] // 连字符后面

		var start, end int64

		// 6. 处理三种格式

		// 格式 1: "-500" (最后 500 字节)
		if startStr == "" {
			if endStr == "" {
				return nil, fmt.Errorf("invalid range format: both start and end are empty")
			}

			// 解析后缀长度
			suffix, err := strconv.ParseInt(endStr, 10, 64)
			if err != nil || suffix <= 0 {
				return nil, fmt.Errorf("invalid range format: invalid suffix")
			}

			// 计算起始位置
			start = size - suffix
			if start < 0 {
				start = 0 // 如果请求的字节数超过文件大小，从头开始
			}
			end = size - 1

		} else {
			// 格式 2: "1000-" (从 1000 到末尾)
			// 格式 3: "0-999" (固定范围)

			// 解析起始位置
			var err error
			start, err = strconv.ParseInt(startStr, 10, 64)
			if err != nil || start < 0 {
				return nil, fmt.Errorf("invalid range format: invalid start")
			}

			if endStr == "" {
				// 格式 2: "1000-"
				end = size - 1
			} else {
				// 格式 3: "0-999"
				end, err = strconv.ParseInt(endStr, 10, 64)
				if err != nil || end < start {
					return nil, fmt.Errorf("invalid range format: invalid end")
				}
			}
		}

		// 7. 验证范围的有效性
		if start >= size {
			// 起始位置超出文件大小
			return nil, fmt.Errorf("range start beyond file size")
		}

		if end >= size {
			// 结束位置超出文件大小，调整为文件末尾
			end = size - 1
		}

		// 8. 添加到结果
		ranges = append(ranges, httpRange{Start: start, End: end})
	}

	return ranges, nil
}
