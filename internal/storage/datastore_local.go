package storage

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// LocalDataStore 本地文件系统存储
// 实现 DataStoreInterface 接口
type LocalDataStore struct {
	basePath string
}

// NewLocalDataStore 创建本地存储
func NewLocalDataStore(basePath string) (DataStoreInterface, error) {
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create base path: %w", err)
	}
	return &LocalDataStore{basePath: basePath}, nil
}

// generatePath 生成存储路径
// MD5 = "a1b2c3d4..." -> data/a1/b2/a1b2c3d4...
func (d *LocalDataStore) generatePath(etag string) string {
	return filepath.Join(
		d.basePath,
		etag[:2],
		etag[2:4],
		etag,
	)
}

// Put 保存对象数据，返回 ETag, 存储路径, 大小
func (d *LocalDataStore) Put(reader io.Reader) (etag, path string, size int64, err error) {
	// 创建临时文件
	tmpFile, err := os.CreateTemp(d.basePath, "upload-*")
	if err != nil {
		return "", "", 0, fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() {
		tmpFile.Close()
		if err != nil {
			os.Remove(tmpPath) // 失败时清理
		}
	}()

	// 边读边计算 MD5
	hash := md5.New()
	tee := io.TeeReader(reader, hash)

	// 写入临时文件
	size, err = io.Copy(tmpFile, tee)
	if err != nil {
		return "", "", 0, fmt.Errorf("failed to write data: %w", err)
	}

	// 计算 ETag (MD5 十六进制)
	etag = hex.EncodeToString(hash.Sum(nil))
	path = d.generatePath(etag)

	// 创建目录
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return "", "", 0, fmt.Errorf("failed to create directory: %w", err)
	}

	// 移动到最终位置
	if err := os.Rename(tmpPath, path); err != nil {
		// 如果文件已存在 (相同 MD5)，直接删除临时文件
		if os.IsExist(err) {
			os.Remove(tmpPath)
			return etag, path, size, nil
		}
		return "", "", 0, fmt.Errorf("failed to move file: %w", err)
	}

	return etag, path, size, nil
}

// Get 读取对象数据
func (d *LocalDataStore) Get(path string) (io.ReadCloser, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	return file, nil
}

// Delete 删除对象数据
func (d *LocalDataStore) Delete(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// Exists 检查文件是否存在
func (d *LocalDataStore) Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
