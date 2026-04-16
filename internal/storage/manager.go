package storage

import (
	"fmt"
	"io"
	"time"

	"mini-s3/internal/model"
)

type Manager struct {
	meta *MetadataStore
	data DataStoreInterface // ⭐ 改成接口类型
}

// NewManager 创建管理器
// 注意: 现在接受接口类型，可以传入任何实现
func NewManager(metaPath string, dataStore DataStoreInterface) (*Manager, error) {
	meta, err := NewMetadataStore(metaPath)
	if err != nil {
		return nil, err
	}

	return &Manager{
		meta: meta,
		data: dataStore,
	}, nil
}

// ========== 新增方法 ==========

// GetObjectMeta 只获取对象元数据（不打开文件）
func (m *Manager) GetObjectMeta(bucket, key string) (*model.ObjectMeta, error) {
	// 直接从 LevelDB 读取
	// 这个操作很快（微秒级），不需要访问磁盘文件
	return m.meta.GetObject(bucket, key)
}

// GetObjectReader 只打开文件流（不读取元数据）
func (m *Manager) GetObjectReader(storagePath string) (io.ReadCloser, error) {
	// 只打开文件，返回 Reader
	// 实际数据读取发生在后续的 io.Copy 或 c.DataFromReader
	return m.data.Get(storagePath)
}

// 为了兼容性，保留原来的便捷构造函数
func NewManagerWithLocal(metaPath, dataPath string) (*Manager, error) {
	meta, err := NewMetadataStore(metaPath)
	if err != nil {
		return nil, err
	} //元数据

	data, err := NewLocalDataStore(dataPath)
	if err != nil {
		meta.Close()
		return nil, err
	} //文件系统数据

	return &Manager{
		meta: meta,
		data: data,
	}, nil
}

func (m *Manager) Close() error {
	return m.meta.Close()
}

// ========== Bucket 操作 (不变) ==========

func (m *Manager) CreateBucket(name, owner, acl string) error {
	meta := &model.BucketMeta{
		Name:        name,
		CreateTime:  time.Now(),
		Owner:       owner,
		ACL:         acl,
		ObjectCount: 0,
		TotalSize:   0,
	}
	return m.meta.CreateBucket(meta)
}

func (m *Manager) GetBucket(name string) (*model.BucketMeta, error) {
	return m.meta.GetBucket(name)
}

func (m *Manager) DeleteBucket(name string) error {
	return m.meta.DeleteBucket(name)
}

// ========== Object 操作 (不变) ==========

func (m *Manager) PutObject(bucket, key, contentType string, reader io.Reader) (*model.ObjectMeta, error) {
	// 1. 检查 Bucket 是否存在
	if !m.meta.BucketExists(bucket) {
		return nil, model.ErrBucketNotFound
	}

	// 2. 保存数据到存储系统 (可能是本地/S3/OSS)
	etag, path, size, err := m.data.Put(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to save data: %w", err)
	}

	// 3. 保存元数据
	meta := &model.ObjectMeta{
		Bucket:      bucket,
		Key:         key,
		Size:        size,
		ETag:        etag,
		StoragePath: path,
		ContentType: contentType,
		CreateTime:  time.Now(),
		ModifyTime:  time.Now(),
	}

	if err := m.meta.PutObject(meta); err != nil {
		// 回滚: 删除已保存的数据
		m.data.Delete(path)
		return nil, fmt.Errorf("failed to save metadata: %w", err)
	}

	return meta, nil
}

// PutObjectWithMetadata 上传对象（带自定义元数据）
func (m *Manager) PutObjectWithMetadata(bucket, key, contentType string, reader io.Reader, customMeta map[string]string) (*model.ObjectMeta, error) {
	// 1. 检查 Bucket 是否存在
	if !m.meta.BucketExists(bucket) {
		return nil, model.ErrBucketNotFound
	}

	// 2. 保存对象数据
	etag, storagePath, size, err := m.data.Put(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to save data: %w", err)
	}

	// 3. 构造元数据
	now := time.Now()
	meta := &model.ObjectMeta{
		Bucket:      bucket,
		Key:         key,
		Size:        size,
		ETag:        etag,
		StoragePath: storagePath,
		ContentType: contentType,
		CreateTime:  now,
		ModifyTime:  now,
		Metadata:    customMeta, // ⭐ 保存自定义元数据
	}

	// 4. 保存元数据到 LevelDB
	if err := m.meta.PutObject(meta); err != nil {
		// 元数据保存失败，删除已保存的数据文件
		m.data.Delete(storagePath)
		return nil, fmt.Errorf("failed to save metadata: %w", err)
	}

	return meta, nil
}
func (m *Manager) GetObject(bucket, key string) (io.ReadCloser, *model.ObjectMeta, error) {
	// 1. 读取元数据
	meta, err := m.meta.GetObject(bucket, key)
	if err != nil {
		return nil, nil, err
	}

	// 2. 读取数据
	reader, err := m.data.Get(meta.StoragePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read data: %w", err)
	}

	return reader, meta, nil
}

func (m *Manager) DeleteObject(bucket, key string) error {
	// 1. 读取元数据
	meta, err := m.meta.GetObject(bucket, key)
	if err != nil {
		return err
	}

	// 2. 删除元数据
	if err := m.meta.DeleteObject(bucket, key); err != nil {
		return err
	}

	// 3. 异步删除数据 (失败不影响元数据)
	go m.data.Delete(meta.StoragePath)

	return nil
}

func (m *Manager) ListObjects(bucket, prefix string, maxKeys int) (*model.ListObjectsResult, error) {
	return m.meta.ListObjects(bucket, prefix, maxKeys)
}
