#!/bin/bash

# API测试脚本
BASE_URL="http://localhost:8080"

echo "Testing PhD Job Platform API..."

# 测试健康检查
echo -e "\n1. Testing health check..."
curl -s "${BASE_URL}/health" | jq '.'

# 测试认证路由
echo -e "\n2. Testing auth routes..."
curl -s "${BASE_URL}/api/v1/auth/" | jq '.'

# 测试统计路由
echo -e "\n3. Testing stats routes..."
curl -s "${BASE_URL}/api/v1/stats" | jq '.'

# 测试不存在的路由
echo -e "\n4. Testing 404 route..."
curl -s "${BASE_URL}/api/v1/nonexistent" | jq '.'

echo -e "\nAPI tests completed!"