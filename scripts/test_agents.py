#!/usr/bin/env python3
"""
LiveKit Agent Testing Script
Tests agent dispatch and interaction scenarios
"""

import asyncio
import aiohttp
import json
import time
import random
import logging
from typing import List, Dict, Any
from dataclasses import dataclass

# Configure logging
logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')
logger = logging.getLogger(__name__)

@dataclass
class AgentTestConfig:
    """Configuration for agent testing"""
    livekit_url: str = "ws://localhost:7880"
    api_key: str = "devkey"
    api_secret: str = "secret"
    base_room_name: str = "agent-test"
    num_rooms: int = 5
    test_duration: int = 60
    agent_types: List[str] = None
    
    def __post_init__(self):
        if self.agent_types is None:
            self.agent_types = ["pt_assessment", "person_agent"]

class AgentTester:
    """Test LiveKit agent dispatch and functionality"""
    
    def __init__(self, config: AgentTestConfig):
        self.config = config
        self.session: aiohttp.ClientSession = None
        self.results = []
        
    async def __aenter__(self):
        self.session = aiohttp.ClientSession()
        return self
        
    async def __aexit__(self, exc_type, exc_val, exc_tb):
        if self.session:
            await self.session.close()
    
    async def create_room_with_agents(self, room_name: str) -> Dict[str, Any]:
        """Create a room and request agent dispatch"""
        try:
            url = f"{self.config.livekit_url.replace('ws://', 'http://')}/twirp/livekit.RoomService/CreateRoom"
            
            headers = {
                "Authorization": f"Bearer {self.config.api_key}:{self.config.api_secret}",
                "Content-Type": "application/json"
            }
            
            # Create room metadata that requests agents
            metadata = {
                "agent_request": {
                    "agents": self.config.agent_types,
                    "type": "agent_test"
                },
                "session_type": "agent_test",
                "created_at": time.time()
            }
            
            data = {
                "name": room_name,
                "empty_timeout": 300,
                "max_participants": 50,
                "metadata": json.dumps(metadata)
            }
            
            async with self.session.post(url, headers=headers, json=data) as response:
                if response.status == 200:
                    result = await response.json()
                    logger.info(f"✅ Room created: {room_name}")
                    return {
                        "success": True,
                        "room": result,
                        "metadata": metadata
                    }
                else:
                    logger.error(f"❌ Failed to create room {room_name}: {response.status}")
                    return {
                        "success": False,
                        "error": f"HTTP {response.status}"
                    }
                    
        except Exception as e:
            logger.error(f"❌ Error creating room {room_name}: {e}")
            return {
                "success": False,
                "error": str(e)
            }
    
    async def check_room_status(self, room_name: str) -> Dict[str, Any]:
        """Check the current status of a room"""
        try:
            url = f"{self.config.livekit_url.replace('ws://', 'http://')}/twirp/livekit.RoomService/GetRoom"
            
            headers = {
                "Authorization": f"Bearer {self.config.api_key}:{self.config.api_secret}",
                "Content-Type": "application/json"
            }
            
            data = {"room": room_name}
            
            async with self.session.post(url, headers=headers, json=data) as response:
                if response.status == 200:
                    result = await response.json()
                    return {
                        "success": True,
                        "room": result
                    }
                else:
                    return {
                        "success": False,
                        "error": f"HTTP {response.status}"
                    }
                    
        except Exception as e:
            return {
                "success": False,
                "error": str(e)
            }
    
    async def test_agent_dispatch(self, room_name: str) -> Dict[str, Any]:
        """Test if agents are properly dispatched to a room"""
        logger.info(f"🧪 Testing agent dispatch for room: {room_name}")
        
        # Create room
        create_result = await self.create_room_with_agents(room_name)
        if not create_result["success"]:
            return {
                "room_name": room_name,
                "success": False,
                "error": create_result["error"],
                "agents_dispatched": 0
            }
        
        # Wait a bit for agents to be dispatched
        await asyncio.sleep(2)
        
        # Check room status
        status_result = await self.check_room_status(room_name)
        if not status_result["success"]:
            return {
                "room_name": room_name,
                "success": False,
                "error": status_result["error"],
                "agents_dispatched": 0
            }
        
        room_info = status_result["room"]
        participants = room_info.get("participants", [])
        
        # Count agent participants
        agent_count = 0
        for participant in participants:
            if participant.get("kind") == "AGENT":
                agent_count += 1
                logger.info(f"   🤖 Agent found: {participant.get('identity', 'Unknown')}")
        
        logger.info(f"   📊 Room participants: {len(participants)}")
        logger.info(f"   🤖 Agents dispatched: {agent_count}")
        
        return {
            "room_name": room_name,
            "success": True,
            "agents_dispatched": agent_count,
            "total_participants": len(participants),
            "room_info": room_info
        }
    
    async def run_agent_tests(self) -> List[Dict[str, Any]]:
        """Run agent dispatch tests for multiple rooms"""
        logger.info(f"🚀 Starting LiveKit Agent Tests")
        logger.info(f"   Rooms: {self.config.num_rooms}")
        logger.info(f"   Agent types: {', '.join(self.config.agent_types)}")
        logger.info(f"   Duration: {self.config.test_duration}s")
        logger.info("")
        
        # Generate room names
        room_names = [f"{self.config.base_room_name}-{i}" for i in range(self.config.config.num_rooms)]
        
        # Test rooms concurrently
        test_tasks = []
        for room_name in room_names:
            task = self.test_agent_dispatch(room_name)
            test_tasks.append(task)
        
        # Run all tests
        self.results = await asyncio.gather(*test_tasks, return_exceptions=True)
        
        # Filter out exceptions
        self.results = [r for r in self.results if isinstance(r, dict)]
        
        return self.results
    
    def generate_report(self) -> str:
        """Generate a test report"""
        if not self.results:
            return "No test results available"
        
        successful_tests = [r for r in self.results if r.get("success")]
        failed_tests = [r for r in self.results if not r.get("success")]
        total_agents = sum(r.get("agents_dispatched", 0) for r in successful_tests)
        expected_agents = len(self.results) * len(self.config.agent_types)
        
        report = f"""
🤖 LiveKit Agent Test Report
{'='*50}

🏗️ Test Configuration:
   Rooms tested: {len(self.results)}
   Agent types: {', '.join(self.config.agent_types)}
   Expected agents: {expected_agents}

📈 Results:
   ✅ Successful tests: {len(successful_tests)}/{len(self.results)}
   ❌ Failed tests: {len(failed_tests)}
   🤖 Total agents dispatched: {total_agents}/{expected_agents}
   📊 Success rate: {(len(successful_tests) / len(self.results)) * 100:.1f}%

📋 Room Details:
"""
        
        for result in self.results:
            if result.get("success"):
                report += f"""
   {result['room_name']}:
     ✅ Success
     🤖 Agents: {result.get('agents_dispatched', 0)}/{len(self.config.agent_types)}
     👥 Total participants: {result.get('total_participants', 0)}
"""
            else:
                report += f"""
   {result['room_name']}:
     ❌ Failed: {result.get('error', 'Unknown error')}
"""
        
        if failed_tests:
            report += f"""
❌ Failure Summary:
"""
            for result in failed_tests:
                report += f"   {result['room_name']}: {result.get('error', 'Unknown error')}\n"
        
        return report

async def main():
    """Main function to run agent tests"""
    config = AgentTestConfig(
        livekit_url="ws://localhost:7880",
        api_key="devkey",
        api_secret="secret",
        num_rooms=3,  # Start with fewer rooms for testing
        test_duration=60,
        agent_types=["pt_assessment", "person_agent"]
    )
    
    async with AgentTester(config) as tester:
        results = await tester.run_agent_tests()
        
        # Generate and print report
        report = tester.generate_report()
        print(report)
        
        # Save results to file
        with open("agent_test_results.json", "w") as f:
            json.dump(results, f, indent=2)
        
        print(f"\n💾 Results saved to agent_test_results.json")

if __name__ == "__main__":
    asyncio.run(main())
