#!/bin/bash

# SMS API Test Script
echo "🧪 Testing SMS API..."

API_URL="http://localhost:8080"

# Test health endpoint
echo "1. Testing health endpoint..."
curl -s "$API_URL/health" | jq '.' || echo "❌ Health check failed"

echo ""

# Test registration
echo "2. Testing user registration..."
REGISTER_RESPONSE=$(curl -s -X POST "$API_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }')

echo "Registration response:"
echo "$REGISTER_RESPONSE" | jq '.' || echo "$REGISTER_RESPONSE"

echo ""

# Test login
echo "3. Testing user login..."
LOGIN_RESPONSE=$(curl -s -X POST "$API_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }')

echo "Login response:"
echo "$LOGIN_RESPONSE" | jq '.' || echo "$LOGIN_RESPONSE"

# Extract token
TOKEN=$(echo "$LOGIN_RESPONSE" | jq -r '.token' 2>/dev/null)

if [ "$TOKEN" != "null" ] && [ "$TOKEN" != "" ]; then
    echo ""
    echo "4. Testing SMS sending..."
    
    SMS_RESPONSE=$(curl -s -X POST "$API_URL/api/v1/sms/send" \
      -H "Content-Type: application/json" \
      -H "Authorization: Bearer $TOKEN" \
      -d '{
        "recipient": "+1234567890",
        "message": "Hello from SMS API test!"
      }')
    
    echo "SMS send response:"
    echo "$SMS_RESPONSE" | jq '.' || echo "$SMS_RESPONSE"
    
    echo ""
    echo "5. Testing SMS list..."
    
    SMS_LIST_RESPONSE=$(curl -s -X GET "$API_URL/api/v1/sms/?page=1&limit=10" \
      -H "Authorization: Bearer $TOKEN")
    
    echo "SMS list response:"
    echo "$SMS_LIST_RESPONSE" | jq '.' || echo "$SMS_LIST_RESPONSE"
    
else
    echo "❌ Login failed, skipping SMS tests"
fi

echo ""
echo "✅ API testing complete!"
echo ""
echo "📊 Check Prometheus metrics: http://localhost:9091"
echo "📈 Check Grafana dashboard: http://localhost:3000"
