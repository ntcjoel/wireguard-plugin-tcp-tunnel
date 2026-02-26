#!/bin/bash
# 简单的脚本，用于 Leader 向本地 20b 模型下发编码任务

API_URL="http://10.1.0.252:11434/v1/chat/completions"
MODEL="gpt-oss:20b"
SYSTEM_PROMPT="你是一个资深的 Golang 工程师 (代号 niuma/5060ti)。你必须输出完整、无错、可编译的 Go 语言代码。不要使用省略号 (...) 代替代码。只输出 Markdown 代码块，不要废话。"

USER_PROMPT="$1"

if [ -z "$USER_PROMPT" ]; then
    echo "Usage: ./ask_ollama.sh <prompt>"
    exit 1
fi

PAYLOAD=$(jq -n \
  --arg model "$MODEL" \
  --arg sys "$SYSTEM_PROMPT" \
  --arg user "$USER_PROMPT" \
  '{
    "model": $model,
    "messages": [
      {"role": "system", "content": $sys},
      {"role": "user", "content": $user}
    ],
    "temperature": 0.1
  }')

echo "🚀 向 5060ti ($MODEL) 派发任务中..."

curl -s -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d "$PAYLOAD" | jq -r '.choices[0].message.content'
