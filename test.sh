#!/bin/bash

# DDD 示例项目测试脚本
# 用于测试用户管理系统的 RESTful API

# 服务器地址
BASE_URL="http://localhost:8080/api"

echo "========================================="
echo "DDD 领域驱动设计示例 - 用户管理系统测试"
echo "========================================="
echo ""

# 1. 创建用户
echo "1. 创建用户张三"
echo "----------------------------------------"
curl -X POST "$BASE_URL/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三",
    "email": "zhangsan@example.com",
    "phone": "13800138000"
  }'
echo -e "\n"

# 2. 创建用户李四
echo "2. 创建用户李四"
echo "----------------------------------------"
curl -X POST "$BASE_URL/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "李四",
    "email": "lisi@example.com",
    "phone": "13900139000"
  }'
echo -e "\n"

# 3. 查询用户列表
echo "3. 查询用户列表"
echo "----------------------------------------"
curl -X GET "$BASE_URL/users"
echo -e "\n"

# 4. 查询用户详情
echo "4. 查询用户详情"
echo "----------------------------------------"
curl -X GET "$BASE_URL/users/zhangsan-id"
echo -e "\n"

# 5. 更新用户
echo "5. 更新用户张三的信息"
echo "----------------------------------------"
curl -X PUT "$BASE_URL/users/zhangsan-id" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三（更新）",
    "email": "zhangsan_updated@example.com"
  }'
echo -e "\n"

# 6. 测试邮箱唯一性
echo "6. 测试邮箱唯一性（创建重复邮箱的用户）"
echo "----------------------------------------"
curl -X POST "$BASE_URL/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "王五",
    "email": "zhangsan@example.com",
    "phone": "13700137000"
  }'
echo -e "\n"

# 7. 测试手机号唯一性
echo "7. 测试手机号唯一性（创建重复手机号的用户）"
echo "----------------------------------------"
curl -X POST "$BASE_URL/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "赵六",
    "email": "zhaoliu@example.com",
    "phone": "13800138000"
  }'
echo -e "\n"

# 8. 测试邮箱格式验证
echo "8. 测试邮箱格式验证（创建邮箱格式错误的用户）"
echo "----------------------------------------"
curl -X POST "$BASE_URL/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "钱七",
    "email": "invalid-email",
    "phone": "13600136000"
  }'
echo -e "\n"

# 9. 测试手机号格式验证
echo "9. 测试手机号格式验证（创建手机号格式错误的用户）"
echo "----------------------------------------"
curl -X POST "$BASE_URL/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "孙八",
    "email": "sunba@example.com",
    "phone": "12345"
  }'
echo -e "\n"

# 10. 删除用户
echo "10. 删除用户"
echo "----------------------------------------"
curl -X DELETE "$BASE_URL/users/zhangsan-id"
echo -e "\n"

# 11. 查询用户列表（确认删除）
echo "11. 查询用户列表（确认删除）"
echo "----------------------------------------"
curl -X GET "$BASE_URL/users"
echo -e "\n"

echo "========================================="
echo "测试完成"
echo "========================================="
