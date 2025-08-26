#!/usr/bin/env python3
"""
Base Agent Class for LiveKit Agents
Provides common functionality to eliminate duplication
"""

import asyncio
import json
import logging
import os
from typing import Dict, List, Any, Optional
from datetime import datetime
from abc import ABC, abstractmethod

from livekit.agents import (
    JobContext,
    JobRequest,
    JobProcess,
    WorkerOptions,
    WorkerType,
    cli,
    llm,
)
from livekit.agents.voice import AgentSession, Agent
from livekit.plugins import silero
from livekit import rtc

# Import local providers
try:
    from vosk_stt_provider import VoskSTT
    VOSK_AVAILABLE = True
except ImportError:
    VOSK_AVAILABLE = False
    VoskSTT = None

try:
    from local_providers import LocalWhisperSTT
    LOCAL_WHISPER_AVAILABLE = True
except ImportError:
    LOCAL_WHISPER_AVAILABLE = False
    LocalWhisperSTT = None

try:
    from piper_tts import TTS as PiperTTS
    PIPER_TTS_AVAILABLE = True
except ImportError:
    PIPER_TTS_AVAILABLE = False
    PiperTTS = None

try:
    from livekit.plugins import openai
    OPENAI_AVAILABLE = True
except ImportError:
    OPENAI_AVAILABLE = False
    openai = None

# Set up logging
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("base-agent")


class BaseAgent(ABC):
    """Base class for all LiveKit agents with common functionality"""
    
    def __init__(self, agent_name: str, config: Dict[str, Any] = None):
        self.agent_name = agent_name
        self.config = config or {}
        self.agent: Optional[Agent] = None
        self.session: Optional[AgentSession] = None
        self.ctx: Optional[JobContext] = None
        
        # Default configuration
        self.default_config = {
            "voice": "en_US-lessac-medium",
            "length_scale": 0.95,
            "use_vosk_stt": True,
            "use_piper_tts": True,
            "ollama_model": "llama2",
            "ollama_base_url": "http://localhost:11434/v1",
            "piper_base_url": "http://localhost:5000"
        }
        
        # Merge with provided config
        if config:
            self.default_config.update(config)
    
    @abstractmethod
    async def initialize_agent(self) -> Agent:
        """Initialize the agent with appropriate prompts and context"""
        pass
    
    @abstractmethod
    async def handle_data_message(self, data_packet) -> None:
        """Handle data messages from other participants"""
        pass
    
    @abstractmethod
    async def setup_event_handlers(self) -> None:
        """Set up event handlers for the session"""
        pass
    
    async def initialize(self, ctx: JobContext):
        """Initialize the agent with common setup"""
        self.ctx = ctx
        
        # Connect to room
        await ctx.connect()
        logger.info(f"Connected to room: {ctx.room.name}")
        
        # Initialize the specific agent
        agent = await self.initialize_agent()
        
        # Create session configuration
        session_kwargs = self._create_session_config()
        
        # Create agent session
        self.session = AgentSession(**session_kwargs)
        
        # Set up event handlers
        await self.setup_event_handlers()
        
        # Set up data message handler
        self._setup_data_handler()
        
        # Send ready message
        await self._send_ready_message()
        
        # Start the session
        await self.session.start(agent, room=ctx.room, room_input_options=self._get_input_options())
        
        logger.info(f"{self.agent_name} agent started successfully")
    
    def _create_session_config(self) -> Dict[str, Any]:
        """Create session configuration based on config"""
        session_kwargs = {
            "vad": silero.VAD.load(),
            "turn_detection": "vad",
            "allow_interruptions": True,
            "min_interruption_duration": 1.5,
        }
        
        # Configure LLM (Ollama via OpenAI-compatible API)
        if OPENAI_AVAILABLE:
            session_kwargs["llm"] = openai.LLM(
                model=self.default_config["ollama_model"],
                base_url=self.default_config["ollama_base_url"],
                api_key="not-needed"
            )
            logger.info(f"Ollama LLM configured: {self.default_config['ollama_model']}")
        
        # Configure STT
        if self.default_config["use_vosk_stt"] and VOSK_AVAILABLE:
            try:
                session_kwargs["stt"] = VoskSTT()
                logger.info("Using Vosk STT")
            except Exception as e:
                logger.error(f"Failed to initialize Vosk STT: {e}")
        elif LOCAL_WHISPER_AVAILABLE:
            try:
                session_kwargs["stt"] = LocalWhisperSTT(model_size="base")
                logger.info("Using local Whisper STT")
            except Exception as e:
                logger.error(f"Failed to initialize Whisper STT: {e}")
        
        # Configure TTS
        if self.default_config["use_piper_tts"] and PIPER_TTS_AVAILABLE:
            try:
                session_kwargs["tts"] = PiperTTS(
                    voice=self.default_config["voice"],
                    length_scale=self.default_config["length_scale"],
                    base_url=self.default_config["piper_base_url"]
                )
                logger.info(f"Using Piper TTS: {self.default_config['voice']}")
            except Exception as e:
                logger.error(f"Failed to initialize Piper TTS: {e}")
        
        return session_kwargs
    
    def _get_input_options(self):
        """Get room input options to listen to agents and humans"""
        from livekit.agents.voice.room_io import RoomInputOptions
        
        return RoomInputOptions(
            participant_kinds=[
                rtc.ParticipantKind.PARTICIPANT_KIND_STANDARD,
                rtc.ParticipantKind.PARTICIPANT_KIND_SIP,
                rtc.ParticipantKind.PARTICIPANT_KIND_AGENT,
            ]
        )
    
    def _setup_data_handler(self):
        """Set up data message handler"""
        if not self.ctx:
            return
            
        @self.ctx.room.on("data_received")
        def on_data_received(data_packet):
            asyncio.create_task(self.handle_data_message(data_packet))
    
    async def _send_ready_message(self):
        """Send ready message to room"""
        if not self.ctx:
            return
            
        message = {
            "type": "agent_ready",
            "agent_name": self.agent_name,
            "timestamp": datetime.now().isoformat()
        }
        
        # Add agent-specific data
        await self._add_agent_specific_data(message)
        
        # Determine topic based on agent type
        topic = "agent-communication" if self.agent_name == "person_agent" else "transcripts"
        
        await self.ctx.room.local_participant.publish_data(
            json.dumps(message).encode('utf-8'),
            topic=topic
        )
    
    async def _add_agent_specific_data(self, message: Dict[str, Any]):
        """Add agent-specific data to ready message - override in subclasses"""
        pass
    
    def _extract_content_text(self, content) -> str:
        """Extract text content from various formats"""
        if isinstance(content, str):
            return content
        elif isinstance(content, list) and len(content) > 0:
            return str(content[0])
        return ""
    
    async def publish_to_transcripts(self, message_type: str, text: str, **kwargs):
        """Publish message to transcripts topic"""
        if not self.ctx:
            return
            
        message = {
            "type": message_type,
            "text": text,
            "timestamp": datetime.now().isoformat(),
            **kwargs
        }
        
        await self.ctx.room.local_participant.publish_data(
            json.dumps(message).encode('utf-8'),
            topic="transcripts"
        )
    
    async def publish_to_agent_communication(self, message_type: str, **kwargs):
        """Publish message to agent-communication topic"""
        if not self.ctx:
            return
            
        message = {
            "type": message_type,
            "timestamp": datetime.now().isoformat(),
            "from_agent": self.agent_name,
            **kwargs
        }
        
        await self.ctx.room.local_participant.publish_data(
            json.dumps(message).encode('utf-8'),
            topic="agent-communication"
        )


class AgentWorker:
    """Worker class that handles agent lifecycle and can be pickled"""
    
    def __init__(self, agent_name: str, agent_class: type, config: Dict[str, Any] = None):
        self.agent_name = agent_name
        self.agent_class = agent_class
        self.config = config or {}
        
        # Log startup
        logger.info(f"🚀 {agent_name} agent worker started and ready to receive jobs")
        logger.info(f"   Agent name: {agent_name}")
        logger.info(f"   Worker type: ROOM")
        logger.info(f"   Waiting for LiveKit to send job requests...")
    
    async def entrypoint(self, ctx: JobContext):
        """Main entry point for the agent"""
        logger.info(f"{self.agent_name} started for room: {ctx.room.name}")
        
        # Create and initialize the agent
        agent = self.agent_class(self.agent_name, self.config)
        await agent.initialize(ctx)
        
        # Keep the agent running
        try:
            while True:
                await asyncio.sleep(1)
        except KeyboardInterrupt:
            logger.info("Agent interrupted, shutting down")
    
    async def request_fnc(self, req: JobRequest):
        """Handle job requests for this agent type"""
        logger.info(f"=== {self.agent_name.upper()} JOB REQUEST RECEIVED ===")
        logger.info(f"Room name: {req.room.name}")
        logger.info(f"Agent name: {req.agent_name}")
        logger.info(f"Expected agent name: {self.agent_name}")
        logger.info(f"Room metadata: {req.room.metadata}")
        
        if req.agent_name == self.agent_name:
            logger.info(f"✅ ACCEPTING job - {self.agent_name}")
            await req.accept()
        else:
            logger.info(f"❌ REJECTING job - not a {self.agent_name} room")
            await req.reject()
    
    def prewarm(self, proc: JobProcess):
        """Preload models and resources"""
        silero.VAD.load()
        logger.info(f"Prewarmed VAD model for {self.agent_name}")