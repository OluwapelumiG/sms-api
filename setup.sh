#!/bin/bash

# SMS API Setup Script
echo "🚀 Setting up SMS API..."

# Check if .env exists
if [ ! -f .env ]; then
    echo "📝 Creating .env file from template..."
    cp .env.example .env
    echo "✅ .env file created! Please edit it with your SMPP provider credentials."
    echo ""
    echo "Required settings in .env:"
    echo "  - SMPP_HOST=your-smpp-provider.com"
    echo "  - SMPP_USERNAME=your_smpp_username"
    echo "  - SMPP_PASSWORD=your_smpp_password"
    echo "  - JWT_SECRET=your-super-secret-jwt-key"
    echo ""
else
    echo "✅ .env file already exists"
fi

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.25+ first."
    exit 1
fi

# Install dependencies
echo "📦 Installing Go dependencies..."
go mod tidy

# Build the application
echo "🔨 Building SMS API..."
go build -o sms-api main.go

if [ $? -eq 0 ]; then
    echo "✅ SMS API built successfully!"
    echo ""
    echo "🎉 Setup complete! Next steps:"
    echo ""
    echo "1. Edit .env file with your SMPP provider credentials"
    echo "2. Start the services:"
    echo "   docker compose up -d"
    echo ""
    echo "3. Or run locally:"
    echo "   ./sms-api"
    echo ""
    echo "4. Test the API:"
    echo "   curl http://localhost:8080/health"
    echo ""
    echo "📚 For more information, see README.md"
else
    echo "❌ Build failed. Please check the errors above."
    exit 1
fi
