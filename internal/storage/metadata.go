package storage

import (
	"encoding/json"
	"fmt"
	"strings"

	"mini-s3/internal/model"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/util"
)

type MetadataStore struct {
	db *leveldb.DB
}

func NewMetadataStore(path string) (*MetadataStore, error) {
	db, err := leveldb.OpenFile(path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to open leveldb: %w", err)
	}
	return &MetadataStore{db: db}, nil
}

func (m *MetadataStore) Close() error {
	return m.db.Close()
}

// ========== Bucket 操作 ==========

func (m *MetadataStore) CreateBucket(meta *model.BucketMeta) error {
	key := fmt.Sprintf("b:%s", meta.Name)

	// 检查是否已存在
	exists, _ := m.db.Has([]byte(key), nil)
	if exists {
		return model.ErrBucketAlreadyExists
	}

	value, err := json.Marshal(meta)
	if err != nil {
		return err
	}

	return m.db.Put([]byte(key), value, nil)
}

func (m *MetadataStore) GetBucket(name string) (*model.BucketMeta, error) {
	key := fmt.Sprintf("b:%s", name)
	value, err := m.db.Get([]byte(key), nil)
	if err != nil {
		if err == leveldb.ErrNotFound {
			return nil, model.ErrBucketNotFound
		}
		return nil, err
	}

	var meta model.BucketMeta
	if err := json.Unmarshal(value, &meta); err != nil {
		return nil, err
	}

	return &meta, nil
}

func (m *MetadataStore) DeleteBucket(name string) error {
	key := fmt.Sprintf("b:%s", name)

	// 检查是否存在
	exists, _ := m.db.Has([]byte(key), nil)
	if !exists {
		return model.ErrBucketNotFound
	}

	// TODO: 检查 bucket 是否为空

	return m.db.Delete([]byte(key), nil)
}

func (m *MetadataStore) BucketExists(name string) bool {
	key := fmt.Sprintf("b:%s", name)
	exists, _ := m.db.Has([]byte(key), nil)
	return exists
}

// ========== Object 操作 ==========

func (m *MetadataStore) PutObject(meta *model.ObjectMeta) error {
	batch := new(leveldb.Batch)

	// 1. 写对象元数据
	objKey := fmt.Sprintf("o:%s:%s", meta.Bucket, meta.Key)
	value, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	batch.Put([]byte(objKey), value)

	// 2. 写索引 (用于列举)
	idxKey := fmt.Sprintf("i:%s:%s", meta.Bucket, meta.Key)
	batch.Put([]byte(idxKey), []byte(""))

	// 3. 更新 Bucket 统计
	bucketMeta, err := m.GetBucket(meta.Bucket)
	if err != nil {
		return err
	}

	// 检查是否是更新操作
	oldMeta, _ := m.GetObject(meta.Bucket, meta.Key)
	if oldMeta != nil {
		// 更新操作: 减去旧的大小
		bucketMeta.TotalSize -= oldMeta.Size
	} else {
		// 新建操作: 对象数加 1
		bucketMeta.ObjectCount++
	}

	bucketMeta.TotalSize += meta.Size
	bucketValue, _ := json.Marshal(bucketMeta)
	bucketKey := fmt.Sprintf("b:%s", meta.Bucket)
	batch.Put([]byte(bucketKey), bucketValue)

	// 原子提交
	return m.db.Write(batch, nil)
}

func (m *MetadataStore) GetObject(bucket, key string) (*model.ObjectMeta, error) {
	objKey := fmt.Sprintf("o:%s:%s", bucket, key)
	value, err := m.db.Get([]byte(objKey), nil)
	if err != nil {
		if err == leveldb.ErrNotFound {
			return nil, model.ErrObjectNotFound
		}
		return nil, err
	}

	var meta model.ObjectMeta
	if err := json.Unmarshal(value, &meta); err != nil {
		return nil, err
	}

	return &meta, nil
}

func (m *MetadataStore) DeleteObject(bucket, key string) error {
	batch := new(leveldb.Batch)

	// 1. 读取旧元数据
	objKey := fmt.Sprintf("o:%s:%s", bucket, key)
	oldData, err := m.db.Get([]byte(objKey), nil)
	if err != nil {
		if err == leveldb.ErrNotFound {
			return model.ErrObjectNotFound
		}
		return err
	}

	var oldMeta model.ObjectMeta
	if err := json.Unmarshal(oldData, &oldMeta); err != nil {
		return err
	}

	// 2. 删除元数据和索引
	batch.Delete([]byte(objKey))
	idxKey := fmt.Sprintf("i:%s:%s", bucket, key)
	batch.Delete([]byte(idxKey))

	// 3. 更新 Bucket 统计
	bucketMeta, err := m.GetBucket(bucket)
	if err != nil {
		return err
	}
	bucketMeta.ObjectCount--
	bucketMeta.TotalSize -= oldMeta.Size
	bucketValue, _ := json.Marshal(bucketMeta)
	bucketKey := fmt.Sprintf("b:%s", bucket)
	batch.Put([]byte(bucketKey), bucketValue)

	// 原子提交
	return m.db.Write(batch, nil)
}

func (m *MetadataStore) ListObjects(bucket, prefix string, maxKeys int) (*model.ListObjectsResult, error) {
	// 构造扫描范围
	startKey := fmt.Sprintf("i:%s:%s", bucket, prefix)
	endKey := fmt.Sprintf("i:%s:%s\xff", bucket, prefix)

	iter := m.db.NewIterator(&util.Range{
		Start: []byte(startKey),
		Limit: []byte(endKey),
	}, nil)
	defer iter.Release()

	var objects []*model.ObjectMeta
	count := 0

	for iter.Next() && count < maxKeys {
		// 从索引 Key 提取 object key
		indexKey := string(iter.Key()) // "i:bucket:object_key"
		parts := strings.SplitN(indexKey, ":", 3)
		if len(parts) < 3 {
			continue
		}
		objectKey := parts[2]

		// 读取完整元数据
		metaKey := fmt.Sprintf("o:%s:%s", bucket, objectKey)
		metaData, err := m.db.Get([]byte(metaKey), nil)
		if err != nil {
			continue
		}

		var obj model.ObjectMeta
		if err := json.Unmarshal(metaData, &obj); err != nil {
			continue
		}

		objects = append(objects, &obj)
		count++
	}

	result := &model.ListObjectsResult{
		Bucket:      bucket,
		Prefix:      prefix,
		Objects:     objects,
		Count:       count,
		IsTruncated: iter.Next(), // 还有更多数据
	}

	return result, iter.Error()
}
