package storage

import "io"

// DataStoreInterface 数据存储接口
// 这样设计后，可以轻松切换本地/S3/OSS 等存储
type DataStoreInterface interface {
	// Put 保存对象
	// 返回: (ETag, 存储路径, 大小, 错误)
	Put(reader io.Reader) (etag, path string, size int64, err error)

	// Get 获取对象
	Get(path string) (io.ReadCloser, error)

	// Delete 删除对象
	Delete(path string) error

	// Exists 检查对象是否存在
	Exists(path string) bool
}
