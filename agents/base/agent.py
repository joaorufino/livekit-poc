#!/usr/bin/env python3
"""
Base Agent Class for WebRTC LiveKit Agents
Provides common functionality for all specialized agents
"""

import asyncio
import logging
from abc import ABC, abstractmethod
from typing import Dict, Any, Optional, List
from dataclasses import dataclass, field
from datetime import datetime
import json

from livekit.agents import (
    Agent,
    AgentSession,
    JobContext,
    RunContext,
    WorkerOptions,
    llm,
    stt,
    tts,
)
from livekit import rtc
import redis.asyncio as redis
from prometheus_client import Counter, Histogram, Gauge
import structlog

# Structured logging
structlog.configure(
    processors=[
        structlog.stdlib.filter_by_level,
        structlog.stdlib.add_logger_name,
        structlog.stdlib.add_log_level,
        structlog.stdlib.PositionalArgumentsFormatter(),
        structlog.processors.TimeStamper(fmt="iso"),
        structlog.processors.StackInfoRenderer(),
        structlog.processors.format_exc_info,
        structlog.processors.UnicodeDecoder(),
        structlog.processors.JSONRenderer()
    ],
    context_class=dict,
    logger_factory=structlog.stdlib.LoggerFactory(),
    cache_logger_on_first_use=True,
)

# Metrics
agent_messages = Counter('agent_messages_total', 'Total messages processed', ['agent_type', 'message_type'])
agent_latency = Histogram('agent_processing_latency_seconds', 'Agent processing latency', ['agent_type', 'operation'])
agent_errors = Counter('agent_errors_total', 'Total agent errors', ['agent_type', 'error_type'])
active_sessions = Gauge('agent_active_sessions', 'Number of active agent sessions', ['agent_type'])


@dataclass
class AgentConfig:
    """Configuration for base agent"""
    name: str
    version: str = "1.0.0"
    redis_url: str = "redis://localhost:6379"
    log_level: str = "INFO"
    metrics_enabled: bool = True
    max_retries: int = 3
    timeout_seconds: int = 30
    capabilities: List[str] = field(default_factory=list)


@dataclass
class SessionState:
    """Maintains session state for an agent"""
    session_id: str
    room_name: str
    participant_id: str
    started_at: datetime
    metadata: Dict[str, Any] = field(default_factory=dict)
    transcript: List[Dict[str, str]] = field(default_factory=list)
    error_count: int = 0


class BaseAgent(ABC):
    """
    Base class for all LiveKit agents
    Provides common functionality: logging, metrics, state management, error handling
    """
    
    def __init__(self, config: AgentConfig):
        self.config = config
        self.logger = structlog.get_logger(config.name)
        self.redis_client: Optional[redis.Redis] = None
        self.session_state: Optional[SessionState] = None
        self.agent: Optional[Agent] = None
        self._shutdown_event = asyncio.Event()
        
    async def initialize(self):
        """Initialize agent resources"""
        try:
            # Connect to Redis for state management
            self.redis_client = redis.from_url(
                self.config.redis_url,
                encoding="utf-8",
                decode_responses=True
            )
            await self.redis_client.ping()
            self.logger.info("redis_connected", url=self.config.redis_url)
            
            # Register agent capabilities
            await self._register_capabilities()
            
        except Exception as e:
            self.logger.error("initialization_failed", error=str(e))
            raise
    
    async def _register_capabilities(self):
        """Register agent capabilities in Redis"""
        if self.redis_client and self.config.capabilities:
            key = f"agent:capabilities:{self.config.name}"
            await self.redis_client.hset(
                key,
                mapping={
                    "name": self.config.name,
                    "version": self.config.version,
                    "capabilities": json.dumps(self.config.capabilities),
                    "registered_at": datetime.utcnow().isoformat()
                }
            )
            await self.redis_client.expire(key, 3600)  # 1 hour TTL
    
    async def start_session(self, ctx: JobContext):
        """Start a new agent session"""
        try:
            # Create session state
            self.session_state = SessionState(
                session_id=ctx.job.id,
                room_name=ctx.job.room.name,
                participant_id="",
                started_at=datetime.utcnow()
            )
            
            # Track active session
            active_sessions.labels(agent_type=self.config.name).inc()
            
            # Connect to room
            await ctx.connect()
            
            # Get participant info
            room = ctx.room
            self.session_state.participant_id = room.local_participant.sid
            
            # Store session in Redis
            await self._store_session_state()
            
            self.logger.info(
                "session_started",
                session_id=self.session_state.session_id,
                room=self.session_state.room_name
            )
            
            # Call agent-specific initialization
            await self.on_session_start(ctx)
            
        except Exception as e:
            agent_errors.labels(agent_type=self.config.name, error_type="session_start").inc()
            self.logger.error("session_start_failed", error=str(e))
            raise
    
    async def handle_message(self, message: Dict[str, Any]) -> Dict[str, Any]:
        """Handle incoming messages with error handling and metrics"""
        start_time = asyncio.get_event_loop().time()
        message_type = message.get("type", "unknown")
        
        try:
            # Track message
            agent_messages.labels(
                agent_type=self.config.name,
                message_type=message_type
            ).inc()
            
            # Process message
            response = await self.process_message(message)
            
            # Track latency
            latency = asyncio.get_event_loop().time() - start_time
            agent_latency.labels(
                agent_type=self.config.name,
                operation="message_processing"
            ).observe(latency)
            
            # Store in transcript
            if self.session_state:
                self.session_state.transcript.append({
                    "timestamp": datetime.utcnow().isoformat(),
                    "type": "message",
                    "input": message,
                    "output": response,
                    "latency_ms": latency * 1000
                })
                await self._store_session_state()
            
            return response
            
        except Exception as e:
            agent_errors.labels(
                agent_type=self.config.name,
                error_type="message_processing"
            ).inc()
            
            self.logger.error(
                "message_processing_failed",
                message=message,
                error=str(e)
            )
            
            # Increment error count
            if self.session_state:
                self.session_state.error_count += 1
                
            # Return error response
            return {
                "type": "error",
                "error": str(e),
                "message_id": message.get("id")
            }
    
    async def _store_session_state(self):
        """Store session state in Redis"""
        if self.redis_client and self.session_state:
            key = f"session:{self.session_state.session_id}"
            value = json.dumps({
                "session_id": self.session_state.session_id,
                "room_name": self.session_state.room_name,
                "participant_id": self.session_state.participant_id,
                "started_at": self.session_state.started_at.isoformat(),
                "metadata": self.session_state.metadata,
                "transcript_length": len(self.session_state.transcript),
                "error_count": self.session_state.error_count,
                "agent_name": self.config.name
            })
            await self.redis_client.setex(key, 7200, value)  # 2 hour TTL
    
    async def broadcast_event(self, event_type: str, data: Dict[str, Any]):
        """Broadcast event to other agents via Redis pub/sub"""
        if self.redis_client:
            channel = f"agent:events:{self.session_state.room_name}"
            message = json.dumps({
                "type": event_type,
                "agent": self.config.name,
                "session_id": self.session_state.session_id,
                "timestamp": datetime.utcnow().isoformat(),
                "data": data
            })
            await self.redis_client.publish(channel, message)
    
    async def subscribe_to_events(self, callback):
        """Subscribe to events from other agents"""
        if self.redis_client and self.session_state:
            pubsub = self.redis_client.pubsub()
            channel = f"agent:events:{self.session_state.room_name}"
            await pubsub.subscribe(channel)
            
            async for message in pubsub.listen():
                if message["type"] == "message":
                    try:
                        event = json.loads(message["data"])
                        await callback(event)
                    except Exception as e:
                        self.logger.error("event_processing_failed", error=str(e))
    
    async def cleanup(self):
        """Clean up agent resources"""
        try:
            # Decrement active sessions
            if self.session_state:
                active_sessions.labels(agent_type=self.config.name).dec()
                
                # Store final state
                await self._store_session_state()
                
                self.logger.info(
                    "session_ended",
                    session_id=self.session_state.session_id,
                    duration_seconds=(
                        datetime.utcnow() - self.session_state.started_at
                    ).total_seconds()
                )
            
            # Close Redis connection
            if self.redis_client:
                await self.redis_client.close()
            
            # Call agent-specific cleanup
            await self.on_cleanup()
            
        except Exception as e:
            self.logger.error("cleanup_failed", error=str(e))
    
    async def shutdown(self):
        """Graceful shutdown"""
        self.logger.info("shutdown_initiated")
        self._shutdown_event.set()
        await self.cleanup()
    
    # Abstract methods to be implemented by subclasses
    @abstractmethod
    async def on_session_start(self, ctx: JobContext):
        """Called when session starts"""
        pass
    
    @abstractmethod
    async def process_message(self, message: Dict[str, Any]) -> Dict[str, Any]:
        """Process incoming message and return response"""
        pass
    
    @abstractmethod
    async def on_cleanup(self):
        """Called during cleanup"""
        pass


class AgentOrchestrator:
    """
    Orchestrates multiple agents in a room
    Handles agent coordination and message routing
    """
    
    def __init__(self, redis_url: str = "redis://localhost:6379"):
        self.redis_url = redis_url
        self.redis_client: Optional[redis.Redis] = None
        self.agents: Dict[str, BaseAgent] = {}
        self.logger = structlog.get_logger("orchestrator")
        
    async def initialize(self):
        """Initialize orchestrator"""
        self.redis_client = redis.from_url(
            self.redis_url,
            encoding="utf-8",
            decode_responses=True
        )
        await self.redis_client.ping()
        
    async def register_agent(self, agent: BaseAgent):
        """Register an agent with the orchestrator"""
        await agent.initialize()
        self.agents[agent.config.name] = agent
        self.logger.info("agent_registered", name=agent.config.name)
        
    async def route_message(self, message: Dict[str, Any]) -> Dict[str, Any]:
        """Route message to appropriate agent"""
        target_agent = message.get("target_agent")
        
        if target_agent and target_agent in self.agents:
            return await self.agents[target_agent].handle_message(message)
        else:
            # Broadcast to all agents
            responses = {}
            for name, agent in self.agents.items():
                try:
                    responses[name] = await agent.handle_message(message)
                except Exception as e:
                    self.logger.error(
                        "agent_message_failed",
                        agent=name,
                        error=str(e)
                    )
            return responses
    
    async def coordinate_agents(self, task: Dict[str, Any]):
        """Coordinate multiple agents for complex tasks"""
        task_type = task.get("type")
        
        # Define coordination patterns
        if task_type == "assessment_with_video":
            # PT assessment with video analysis
            assessment_agent = self.agents.get("pt_assessment")
            video_agent = self.agents.get("video_analysis")
            
            if assessment_agent and video_agent:
                # Start both agents in parallel
                results = await asyncio.gather(
                    assessment_agent.handle_message({"type": "start_assessment"}),
                    video_agent.handle_message({"type": "start_analysis"}),
                    return_exceptions=True
                )
                return {"assessment": results[0], "video": results[1]}
        
        return {"error": "Unknown task type"}
    
    async def cleanup(self):
        """Clean up all agents"""
        for agent in self.agents.values():
            await agent.cleanup()
        
        if self.redis_client:
            await self.redis_client.close()