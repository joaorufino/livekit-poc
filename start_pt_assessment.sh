#!/bin/bash
# PT Assessment Agent Startup Script

set -e

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}🎯 Starting PT Assessment Agent...${NC}"
echo -e "${BLUE}Press Ctrl+C to stop${NC}"
echo ""

# Check if we're in the right directory
if [[ ! -d "agents" ]]; then
    echo -e "${YELLOW}Error: agents directory not found. Please run this script from the repository root.${NC}"
    exit 1
fi

# Change to agents directory
cd agents

# Check if the clean agent file exists
if [[ ! -f "pt_assessment_agent_clean.py" ]]; then
    echo -e "${YELLOW}Error: pt_assessment_agent_clean.py not found.${NC}"
    exit 1
fi

# Check if virtual environment exists
if [[ ! -d "venv" ]]; then
    echo -e "${YELLOW}Virtual environment not found. Creating one...${NC}"
    python3 -m venv venv
fi

# Activate virtual environment
echo -e "${BLUE}Activating virtual environment...${NC}"
source venv/bin/activate

# Install requirements if needed
if [[ -f "requirements.txt" ]]; then
    echo -e "${BLUE}Installing/updating requirements...${NC}"
    pip install -r requirements.txt
fi

# Set environment variables
export AGENT_NAME="pt_assessment"
export OLLAMA_MODEL="llama2"
export USE_VOSK_STT="true"
export USE_PIPER_TTS="true"
export LIVEKIT_WORKER_MEMORY_WARN_MB="4000"
export LIVEKIT_WORKER_MEMORY_LIMIT_MB="5120"

# LiveKit configuration
export LIVEKIT_URL=ws://localhost:7880
export LIVEKIT_API_KEY=devkey
export LIVEKIT_API_SECRET=secret

# Check if Ollama is running
if ! curl -s http://localhost:11434/api/tags > /dev/null 2>&1; then
    echo -e "${YELLOW}Warning: Ollama is not running on localhost:11434${NC}"
    echo -e "${YELLOW}Please start Ollama with: ollama serve${NC}"
    echo ""
fi

# Check if Piper TTS is running (if enabled)
if [[ "$USE_PIPER_TTS" == "true" ]]; then
    if ! curl -s http://localhost:5000/health > /dev/null 2>&1; then
        echo -e "${YELLOW}Warning: Piper TTS is not running on localhost:5000${NC}"
        echo -e "${YELLOW}Please start Piper TTS server${NC}"
        echo ""
    fi
fi

# Start the agent
echo -e "${GREEN}Starting PT Assessment Agent on port 8081...${NC}"
echo -e "${BLUE}Press Ctrl+C to stop${NC}"
echo ""

python pt_assessment_agent_clean.py start
