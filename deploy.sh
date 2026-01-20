#!/bin/bash

echo "🔨 Building image..."
podman build -t goravel-app .

echo "🗑️  Removing old container..."
podman stop goravel 2>/dev/null || true
podman rm goravel 2>/dev/null || true

echo "⚙️  Updating .env..."
sed -i 's/DB_HOST=.*/DB_HOST=127.0.0.1/' .env

echo "🚀 Starting container..."
podman run -d \
  --name goravel \
  --network host \
  -v $(pwd)/.env:/www/.env:ro \
  --restart=always \
  goravel-app

echo "✅ Done! Checking logs..."
sleep 2
podman logs goravel

echo ""
echo "📊 Container status:"
podman ps | grep goravel

echo ""
echo "🌐 App running at: http://localhost:3000"