#!/bin/bash
set -e

echo "🏥 Starting Sword Health PT Assessment Agent"
echo "=============================================="

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if virtual environment exists
if [ ! -d "venv" ]; then
    echo "❌ Virtual environment not found. Please run setup.sh first."
    exit 1
fi

# Activate virtual environment
source venv/bin/activate || {
    echo "❌ Failed to activate virtual environment"
    exit 1
}

echo "✅ Python environment activated"

# Load environment variables
if [ -f ".env" ]; then
    export $(cat .env | grep -v '^#' | xargs)
    echo "✅ Environment configured"
else
    echo "⚠️  No .env file found. Using defaults."
fi

# Check if Ollama is running
if ! curl -s http://localhost:11434/api/tags > /dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  Ollama doesn't seem to be running.${NC}"
    echo "Starting Ollama in the background..."
    ollama serve > /dev/null 2>&1 &
    sleep 3
fi

# Parse command argument (default to 'dev' for development)
COMMAND=${1:-dev}

case $COMMAND in
    dev)
        echo "🚀 Starting PT Assessment Agent in DEVELOPMENT mode..."
        echo "This will connect to LiveKit and wait for rooms to be created."
        echo ""
        echo "LiveKit URL: ${LIVEKIT_URL:-ws://localhost:7880}"
        echo ""
        # Set memory limits to avoid warnings with AI models
        export LIVEKIT_WORKER_MEMORY_WARN_MB=2000
        export LIVEKIT_WORKER_MEMORY_LIMIT_MB=4000
        # Use LiveKit CLI's dev command for development with hot reload
        python pt_assessment_agent.py dev
        ;;
    
    start)
        echo "🚀 Starting PT Assessment Agent in PRODUCTION mode..."
        echo "Agent will wait for room job requests from LiveKit"
        # Set memory limits to avoid warnings with AI models
        export LIVEKIT_WORKER_MEMORY_WARN_MB=2000
        export LIVEKIT_WORKER_MEMORY_LIMIT_MB=4000
        # Use LiveKit CLI's start command for production
        python pt_assessment_agent.py start
        ;;
    
    worker)
        echo "🚀 Starting PT Assessment Agent as a worker..."
        echo "Agent will wait for room job requests from LiveKit"
        # Direct python execution for manual testing
        python pt_assessment_agent.py
        ;;
    
    connect)
        if [ -z "$2" ]; then
            echo "❌ Room name required for connect command"
            echo "Usage: $0 connect <room-name>"
            exit 1
        fi
        echo "🚀 Connecting to room: $2"
        python pt_assessment_agent.py connect --room "$2"
        ;;
    
    *)
        echo "Usage: $0 [dev|start|worker|connect <room-name>]"
        echo ""
        echo "Commands:"
        echo "  dev      - Start in development mode with hot reload (default)"
        echo "  start    - Start in production mode"
        echo "  worker   - Start as a basic worker (manual mode)"
        echo "  connect  - Connect to a specific room"
        exit 1
        ;;
esac
