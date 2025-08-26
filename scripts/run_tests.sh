#!/bin/bash
# LiveKit Testing Script
# Run various tests to stress test your LiveKit deployment

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Default values
TEST_TYPE="agent"
LIVEKIT_URL="ws://localhost:7880"
API_KEY="devkey"
API_SECRET="secret"
NUM_ROOMS=5
PARTICIPANTS_PER_ROOM=20
TEST_DURATION=300

# Function to print usage
print_usage() {
    echo -e "${BLUE}LiveKit Testing Script${NC}"
    echo ""
    echo "Usage: $0 [OPTIONS] [TEST_TYPE]"
    echo ""
    echo "Test Types:"
    echo "  agent        Test agent dispatch (default)"
    echo "  load         Full load testing with participants"
    echo "  quick        Quick agent dispatch test (3 rooms)"
    echo "  stress       Stress test (20 rooms, 50 participants)"
    echo ""
    echo "Options:"
    echo "  -u, --url URL        LiveKit URL (default: ws://localhost:7880)"
    echo "  -k, --key KEY        API key (default: devkey)"
    echo "  -s, --secret SECRET  API secret (default: secret)"
    echo "  -r, --rooms NUM      Number of rooms (default: 5)"
    echo "  -p, --participants NUM  Participants per room (default: 20)"
    echo "  -d, --duration SEC   Test duration in seconds (default: 300)"
    echo "  -h, --help           Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0 agent                    # Test agent dispatch"
    echo "  $0 load -r 10 -p 30        # Load test with 10 rooms, 30 participants each"
    echo "  $0 stress                   # Heavy stress test"
    echo "  $0 -u wss://your-livekit.com -k your_key -s your_secret"
    echo ""
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -u|--url)
            LIVEKIT_URL="$2"
            shift 2
            ;;
        -k|--key)
            API_KEY="$2"
            shift 2
            ;;
        -s|--secret)
            API_SECRET="$2"
            shift 2
            ;;
        -r|--rooms)
            NUM_ROOMS="$2"
            shift 2
            ;;
        -p|--participants)
            PARTICIPANTS_PER_ROOM="$2"
            shift 2
            ;;
        -d|--duration)
            TEST_DURATION="$2"
            shift 2
            ;;
        -h|--help)
            print_usage
            exit 0
            ;;
        agent|load|quick|stress)
            TEST_TYPE="$1"
            shift
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            print_usage
            exit 1
            ;;
    esac
done

# Check if we're in the right directory
if [[ ! -d "scripts" ]]; then
    echo -e "${RED}Error: scripts directory not found. Please run this script from the repository root.${NC}"
    exit 1
fi

# Check if Python is available
if ! command -v python3 &> /dev/null; then
    echo -e "${RED}Error: Python 3 is required but not installed.${NC}"
    exit 1
fi

# Check if required packages are installed
echo -e "${BLUE}Checking dependencies...${NC}"
python3 -c "import aiohttp, asyncio" 2>/dev/null || {
    echo -e "${YELLOW}Installing required packages...${NC}"
    pip3 install aiohttp
}

# Set test configuration based on type
case $TEST_TYPE in
    "agent")
        echo -e "${GREEN}🧪 Running Agent Dispatch Test${NC}"
        echo -e "${BLUE}   Rooms: ${NUM_ROOMS}${NC}"
        echo -e "${BLUE}   Agents: pt_assessment, person_agent${NC}"
        echo ""
        
        cd scripts
        python3 test_agents.py
        ;;
        
    "load")
        echo -e "${GREEN}🚀 Running Load Test${NC}"
        echo -e "${BLUE}   Rooms: ${NUM_ROOMS}${NC}"
        echo -e "${BLUE}   Participants per room: ${PARTICIPANTS_PER_ROOM}${NC}"
        echo -e "${BLUE}   Duration: ${TEST_DURATION}s${NC}"
        echo -e "${BLUE}   Total participants: $((NUM_ROOMS * PARTICIPANTS_PER_ROOM))${NC}"
        echo ""
        
        cd scripts
        python3 load_test.py
        ;;
        
    "quick")
        echo -e "${GREEN}⚡ Running Quick Agent Test${NC}"
        echo -e "${BLUE}   Rooms: 3${NC}"
        echo -e "${BLUE}   Agents: pt_assessment, person_agent${NC}"
        echo ""
        
        cd scripts
        python3 -c "
import asyncio
from test_agents import AgentTestConfig, AgentTester

async def quick_test():
    config = AgentTestConfig(
        livekit_url='${LIVEKIT_URL}',
        api_key='${API_KEY}',
        api_secret='${API_SECRET}',
        num_rooms=3,
        test_duration=30
    )
    
    async with AgentTester(config) as tester:
        results = await tester.run_agent_tests()
        report = tester.generate_report()
        print(report)

asyncio.run(quick_test())
"
        ;;
        
    "stress")
        echo -e "${GREEN}💪 Running Stress Test${NC}"
        echo -e "${BLUE}   Rooms: 20${NC}"
        echo -e "${BLUE}   Participants per room: 50${NC}"
        echo -e "${BLUE}   Duration: 600s${NC}"
        echo -e "${BLUE}   Total participants: 1000${NC}"
        echo -e "${YELLOW}   ⚠️  This is a heavy test - make sure your system can handle it!${NC}"
        echo ""
        
        read -p "Are you sure you want to run the stress test? (y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            echo -e "${YELLOW}Stress test cancelled.${NC}"
            exit 0
        fi
        
        cd scripts
        python3 -c "
import asyncio
from load_test import LoadTestConfig, LiveKitLoadTester

async def stress_test():
    config = LoadTestConfig(
        livekit_url='${LIVEKIT_URL}',
        api_key='${API_KEY}',
        api_secret='${API_SECRET}',
        num_rooms=20,
        participants_per_room=50,
        test_duration=600
    )
    
    async with LiveKitLoadTester(config) as tester:
        results = await tester.run_load_test()
        report = tester.generate_report()
        print(report)

asyncio.run(stress_test())
"
        ;;
        
    *)
        echo -e "${RED}Unknown test type: $TEST_TYPE${NC}"
        print_usage
        exit 1
        ;;
esac

echo ""
echo -e "${GREEN}✅ Test completed!${NC}"
echo -e "${BLUE}Check the generated JSON files for detailed results.${NC}"
