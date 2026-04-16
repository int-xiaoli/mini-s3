package tests

import (
	"bytes"
	"os"
	"testing"

	"mini-s3/internal/storage"

	"github.com/stretchr/testify/assert"
)

func TestStorageManager(t *testing.T) {
	// 创建测试目录
	metaPath := "./test_data/metadata"
	dataPath := "./test_data/objects"
	defer os.RemoveAll("./test_data")

	// 方式 1: 使用便捷构造函数（推荐测试用）
	mgr, err := storage.NewManagerWithLocal(metaPath, dataPath)
	assert.NoError(t, err)
	defer mgr.Close()

	// 方式 2: 手动组装（演示接口用法）
	// dataStore, _ := storage.NewLocalDataStore(dataPath)
	// mgr, err := storage.NewManager(metaPath, dataStore)

	// 测试创建 Bucket
	err = mgr.CreateBucket("test-bucket", "admin", "private")
	assert.NoError(t, err)

	// 测试上传对象
	data := []byte("Hello, Mini S3!")
	reader := bytes.NewReader(data)
	meta, err := mgr.PutObject("test-bucket", "test.txt", "text/plain", reader)
	assert.NoError(t, err)
	assert.Equal(t, int64(len(data)), meta.Size)
	assert.NotEmpty(t, meta.ETag)

	// 测试下载对象
	reader2, meta2, err := mgr.GetObject("test-bucket", "test.txt")
	assert.NoError(t, err)
	defer reader2.Close()
	assert.Equal(t, meta.ETag, meta2.ETag)

	// 测试列举对象
	result, err := mgr.ListObjects("test-bucket", "", 10)
	assert.NoError(t, err)
	assert.Equal(t, 1, result.Count)

	// 测试删除对象
	err = mgr.DeleteObject("test-bucket", "test.txt")
	assert.NoError(t, err)
}

// 新增: 测试接口的可替换性
func TestDataStoreInterface(t *testing.T) {
	dataPath := "./test_data/objects2"
	defer os.RemoveAll("./test_data")

	// 通过接口使用
	var dataStore storage.DataStoreInterface
	dataStore, err := storage.NewLocalDataStore(dataPath)
	assert.NoError(t, err)

	// 测试 Put
	data := []byte("interface test")
	etag, path, size, err := dataStore.Put(bytes.NewReader(data))
	assert.NoError(t, err)
	assert.Equal(t, int64(len(data)), size)
	assert.NotEmpty(t, etag)
	assert.NotEmpty(t, path)

	// 测试 Exists
	assert.True(t, dataStore.Exists(path))

	// 测试 Get
	reader, err := dataStore.Get(path)
	assert.NoError(t, err)
	defer reader.Close()

	// 测试 Delete
	err = dataStore.Delete(path)
	assert.NoError(t, err)
	assert.False(t, dataStore.Exists(path))
}

func TestMytest(t *testing.T) {
	// 测试 Mytest 函数
	metaPath := "./test_data/metadata"
	dataPath := "./test_data/objects"
	defer os.RemoveAll("./test_data")

	// 方式 1: 使用便捷构造函数（推荐测试用）
	mgr, err := storage.NewManagerWithLocal(metaPath, dataPath)
	assert.NoError(t, err)
	// 输出结构体指针指向的内容
	t.Logf("结构体内容: %+v", mgr)  // 显示字段名和值
	t.Logf("Go语法格式: %#v", mgr) // 显示完整的Go语法
	t.Logf("类型信息: %T", mgr)    // 显示类型（会显示 *storage.Manager）
	defer mgr.Close()

	assert.NotNil(t, mgr)
}
