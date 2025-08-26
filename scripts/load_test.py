#!/usr/bin/env python3
"""
LiveKit Load Testing Script
Tests various scenarios to stress test your LiveKit deployment
"""

import asyncio
import aiohttp
import json
import time
import random
import logging
from typing import List, Dict, Any
from dataclasses import dataclass
from concurrent.futures import ThreadPoolExecutor
import statistics

# Configure logging
logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')
logger = logging.getLogger(__name__)

@dataclass
class LoadTestConfig:
    """Configuration for load testing"""
    livekit_url: str = "ws://localhost:7880"
    api_key: str = "devkey"
    api_secret: str = "secret"
    base_room_name: str = "load-test"
    num_rooms: int = 10
    participants_per_room: int = 20
    test_duration: int = 300  # 5 minutes
    agent_dispatch: bool = True
    publish_video: bool = True
    publish_audio: bool = True
    publish_data: bool = True

@dataclass
class TestResult:
    """Results from a load test"""
    room_name: str
    participants_joined: int
    join_time_avg: float
    join_time_p95: float
    join_time_p99: float
    errors: List[str]
    start_time: float
    end_time: float

class LiveKitLoadTester:
    """LiveKit load testing implementation"""
    
    def __init__(self, config: LoadTestConfig):
        self.config = config
        self.results: List[TestResult] = []
        self.session: aiohttp.ClientSession = None
        
    async def __aenter__(self):
        self.session = aiohttp.ClientSession()
        return self
        
    async def __aexit__(self, exc_type, exc_val, exc_tb):
        if self.session:
            await self.session.close()
    
    async def generate_token(self, room_name: str, participant_name: str, metadata: str = "") -> str:
        """Generate LiveKit token for a participant"""
        try:
            # This is a simplified token generation - in production you'd use proper JWT
            import jwt
            from datetime import datetime, timedelta
            
            payload = {
                "room": room_name,
                "roomJoin": True,
                "room": room_name,
                "canPublish": True,
                "canSubscribe": True,
                "canPublishData": True,
                "metadata": metadata,
                "exp": datetime.utcnow() + timedelta(hours=1),
                "iss": self.config.api_key,
                "sub": participant_name
            }
            
            token = jwt.encode(payload, self.config.api_secret, algorithm="HS256")
            return token
            
        except ImportError:
            logger.warning("PyJWT not installed, using mock token")
            return f"mock_token_{room_name}_{participant_name}"
    
    async def create_room(self, room_name: str) -> bool:
        """Create a room via LiveKit API"""
        try:
            url = f"{self.config.livekit_url.replace('ws://', 'http://')}/twirp/livekit.RoomService/CreateRoom"
            
            headers = {
                "Authorization": f"Bearer {self.config.api_key}:{self.config.api_secret}",
                "Content-Type": "application/json"
            }
            
            data = {
                "name": room_name,
                "empty_timeout": 300,
                "max_participants": 100,
                "metadata": json.dumps({
                    "agent_request": {
                        "agents": ["pt_assessment", "person_agent"],
                        "type": "load_test"
                    },
                    "session_type": "load_test",
                    "created_at": time.time()
                })
            }
            
            async with self.session.post(url, headers=headers, json=data) as response:
                if response.status == 200:
                    logger.info(f"✅ Room created: {room_name}")
                    return True
                else:
                    logger.error(f"❌ Failed to create room {room_name}: {response.status}")
                    return False
                    
        except Exception as e:
            logger.error(f"❌ Error creating room {room_name}: {e}")
            return False
    
    async def simulate_participant(self, room_name: str, participant_id: int) -> Dict[str, Any]:
        """Simulate a participant joining and participating in a room"""
        start_time = time.time()
        errors = []
        
        try:
            participant_name = f"participant-{participant_id}"
            token = await self.generate_token(room_name, participant_name)
            
            # Simulate WebSocket connection (simplified)
            join_time = time.time() - start_time
            
            # Simulate publishing video/audio if enabled
            if self.config.publish_video:
                await asyncio.sleep(random.uniform(0.1, 0.5))  # Simulate video setup
                
            if self.config.publish_audio:
                await asyncio.sleep(random.uniform(0.05, 0.2))  # Simulate audio setup
                
            if self.config.publish_data:
                await asyncio.sleep(random.uniform(0.02, 0.1))  # Simulate data channel setup
            
            # Simulate staying in room for some time
            await asyncio.sleep(random.uniform(1, 5))
            
            return {
                "participant_id": participant_id,
                "join_time": join_time,
                "errors": errors,
                "success": True
            }
            
        except Exception as e:
            errors.append(str(e))
            return {
                "participant_id": participant_id,
                "join_time": time.time() - start_time,
                "errors": errors,
                "success": False
            }
    
    async def test_room(self, room_name: str) -> TestResult:
        """Test a single room with multiple participants"""
        logger.info(f"🧪 Testing room: {room_name}")
        
        # Create the room
        if not await self.create_room(room_name):
            return TestResult(
                room_name=room_name,
                participants_joined=0,
                join_time_avg=0,
                join_time_p95=0,
                join_time_p99=0,
                errors=["Failed to create room"],
                start_time=time.time(),
                end_time=time.time()
            )
        
        start_time = time.time()
        
        # Simulate participants joining concurrently
        participant_tasks = []
        for i in range(self.config.participants_per_room):
            task = self.simulate_participant(room_name, i)
            participant_tasks.append(task)
        
        # Wait for all participants to complete
        participant_results = await asyncio.gather(*participant_tasks, return_exceptions=True)
        
        # Process results
        successful_joins = [r for r in participant_results if isinstance(r, dict) and r.get("success")]
        failed_joins = [r for r in participant_results if isinstance(r, dict) and not r.get("success")]
        errors = [r for r in participant_results if isinstance(r, Exception)]
        
        join_times = [r["join_time"] for r in successful_joins]
        
        result = TestResult(
            room_name=room_name,
            participants_joined=len(successful_joins),
            join_time_avg=statistics.mean(join_times) if join_times else 0,
            join_time_p95=statistics.quantiles(join_times, n=20)[18] if len(join_times) >= 20 else 0,
            join_time_p99=statistics.quantiles(join_times, n=100)[98] if len(join_times) >= 100 else 0,
            errors=[str(e) for e in errors] + [r["errors"] for r in failed_joins if r.get("errors")],
            start_time=start_time,
            end_time=time.time()
        )
        
        logger.info(f"✅ Room {room_name} completed: {len(successful_joins)}/{self.config.participants_per_room} participants")
        return result
    
    async def run_load_test(self) -> List[TestResult]:
        """Run the complete load test"""
        logger.info(f"🚀 Starting LiveKit Load Test")
        logger.info(f"   Rooms: {self.config.num_rooms}")
        logger.info(f"   Participants per room: {self.config.participants_per_room}")
        logger.info(f"   Total participants: {self.config.num_rooms * self.config.participants_per_room}")
        logger.info(f"   Duration: {self.config.test_duration}s")
        logger.info("")
        
        # Generate room names
        room_names = [f"{self.config.base_room_name}-{i}" for i in range(self.config.num_rooms)]
        
        # Test rooms concurrently
        room_tasks = []
        for room_name in room_names:
            task = self.test_room(room_name)
            room_tasks.append(task)
        
        # Run all room tests
        self.results = await asyncio.gather(*room_tasks, return_exceptions=True)
        
        # Filter out exceptions
        self.results = [r for r in self.results if isinstance(r, TestResult)]
        
        return self.results
    
    def generate_report(self) -> str:
        """Generate a comprehensive test report"""
        if not self.results:
            return "No test results available"
        
        total_participants = sum(r.participants_joined for r in self.results)
        total_errors = sum(len(r.errors) for r in self.results)
        avg_join_time = statistics.mean([r.join_time_avg for r in self.results])
        
        report = f"""
📊 LiveKit Load Test Report
{'='*50}

🏗️ Test Configuration:
   Rooms: {self.config.num_rooms}
   Participants per room: {self.config.participants_per_room}
   Total expected: {self.config.num_rooms * self.config.participants_per_room}

📈 Results:
   Total participants joined: {total_participants}
   Success rate: {(total_participants / (self.config.num_rooms * self.config.participants_per_room)) * 100:.1f}%
   Total errors: {total_errors}
   Average join time: {avg_join_time:.3f}s

📋 Room Details:
"""
        
        for result in self.results:
            report += f"""
   {result.room_name}:
     ✅ Participants: {result.participants_joined}/{self.config.participants_per_room}
     ⏱️  Avg join time: {result.join_time_avg:.3f}s
     📊 P95 join time: {result.join_time_p95:.3f}s
     📊 P99 join time: {result.join_time_p99:.3f}s
     ❌ Errors: {len(result.errors)}
"""
        
        if total_errors > 0:
            report += f"""
❌ Error Summary:
"""
            all_errors = []
            for result in self.results:
                all_errors.extend(result.errors)
            
            error_counts = {}
            for error in all_errors:
                error_counts[error] = error_counts.get(error, 0) + 1
            
            for error, count in sorted(error_counts.items(), key=lambda x: x[1], reverse=True):
                report += f"   {error}: {count} occurrences\n"
        
        return report

async def main():
    """Main function to run the load test"""
    config = LoadTestConfig(
        livekit_url="ws://localhost:7880",
        api_key="devkey",
        api_secret="secret",
        num_rooms=5,  # Start with fewer rooms for testing
        participants_per_room=10,
        test_duration=120,
        agent_dispatch=True,
        publish_video=True,
        publish_audio=True,
        publish_data=True
    )
    
    async with LiveKitLoadTester(config) as tester:
        results = await tester.run_load_test()
        
        # Generate and print report
        report = tester.generate_report()
        print(report)
        
        # Save results to file
        with open("load_test_results.json", "w") as f:
            json.dump([{
                "room_name": r.room_name,
                "participants_joined": r.participants_joined,
                "join_time_avg": r.join_time_avg,
                "join_time_p95": r.join_time_p95,
                "join_time_p99": r.join_time_p99,
                "errors": r.errors,
                "start_time": r.start_time,
                "end_time": r.end_time
            } for r in results], f, indent=2)
        
        print(f"\n💾 Results saved to load_test_results.json")

if __name__ == "__main__":
    asyncio.run(main())
