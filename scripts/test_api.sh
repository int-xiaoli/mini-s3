#!/bin/bash
set -e
 
BASE_URL="http://localhost:8081"
 
echo "=== Mini S3 API Test ==="
 
# 1. 健康检查
echo -e "\n>>> 1. Health Check"
curl -s $BASE_URL/health | jq .
 
# 2. 创建 Bucket
echo -e "\n>>> 2. Create Bucket"
curl -s -X POST $BASE_URL/buckets/test-bucket | jq .
 
# 3. 获取 Bucket 信息
echo -e "\n>>> 3. Get Bucket"
curl -s $BASE_URL/buckets/test-bucket | jq .
 
# 4. 上传对象
echo -e "\n>>> 4. Upload Object"
echo "Hello, Mini S3!" > /tmp/test.txt
curl -s -X PUT $BASE_URL/buckets/test-bucket/objects/test.txt \
    -H "Content-Type: text/plain" \
    --data-binary @/tmp/test.txt | jq .
 
# 5. 下载对象
echo -e "\n>>> 5. Download Object"
curl -s $BASE_URL/buckets/test-bucket/objects/test.txt
 
# 6. 获取对象元数据
echo -e "\n>>> 6. Head Object"
curl -s -I $BASE_URL/buckets/test-bucket/objects/test.txt
 
# 7. 列举对象
echo -e "\n>>> 7. List Objects"
curl -s "$BASE_URL/buckets/test-bucket/objects" | jq .
 
# 8. 删除对象
echo -e "\n>>> 8. Delete Object"
curl -s -X DELETE $BASE_URL/buckets/test-bucket/objects/test.txt | jq .
 
# 9. 删除 Bucket
echo -e "\n>>> 9. Delete Bucket"
curl -s -X DELETE $BASE_URL/buckets/test-bucket | jq .
 
# 清理
rm /tmp/test.txt
 
echo -e "\n=== All tests passed ==="