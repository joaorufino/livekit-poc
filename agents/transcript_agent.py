#!/usr/bin/env python3
"""
Enhanced PT Assessment Agent with Real-time Transcript Broadcasting
Shows both what user says and what agent understands
"""

import asyncio
import json
import logging
import os
from typing import Dict, List, Any, Optional
from dataclasses import dataclass, field
from datetime import datetime

from livekit.agents import (
    Agent,
    AgentSession,
    JobContext,
    JobRequest,
    RunContext,
    WorkerOptions,
    WorkerType,
    cli,
    llm,
    stt,
    tts,
    transcription,
)
from livekit.plugins import silero, openai, deepgram
from livekit import rtc

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("transcript-agent")


@dataclass
class ConversationState:
    """Store conversation state with full transcript"""
    transcript_history: List[Dict[str, Any]] = field(default_factory=list)
    current_speaker: Optional[str] = None
    is_agent_speaking: bool = False
    assessment_data: Dict[str, Any] = field(default_factory=dict)


class TranscriptBroadcaster:
    """Handles transcript broadcasting to room participants"""
    
    def __init__(self, room: rtc.Room):
        self.room = room
        self.topic = "transcripts"
    
    async def broadcast_user_speech(self, text: str, is_final: bool = False):
        """Broadcast what the user is saying"""
        await self._send_transcript({
            "type": "user_speech",
            "text": text,
            "is_final": is_final,
            "speaker": "user",
            "timestamp": datetime.now().isoformat()
        })
    
    async def broadcast_agent_speech(self, text: str):
        """Broadcast what the agent is saying"""
        await self._send_transcript({
            "type": "agent_speech",
            "text": text,
            "speaker": "agent",
            "timestamp": datetime.now().isoformat()
        })
    
    async def broadcast_agent_thinking(self, text: str):
        """Broadcast what the agent is thinking/processing"""
        await self._send_transcript({
            "type": "agent_thinking",
            "text": text,
            "timestamp": datetime.now().isoformat()
        })
    
    async def broadcast_transcript_update(self, transcript_data: Dict):
        """Broadcast full transcript update"""
        await self._send_transcript({
            "type": "transcript_update",
            "data": transcript_data,
            "timestamp": datetime.now().isoformat()
        })
    
    async def _send_transcript(self, data: Dict):
        """Send transcript data to room"""
        try:
            await self.room.local_participant.publish_data(
                json.dumps(data).encode(),
                topic=self.topic,
                reliable=True
            )
            logger.info(f"Broadcast transcript: {data['type']}")
        except Exception as e:
            logger.error(f"Failed to broadcast transcript: {e}")


class EnhancedPTAgent(Agent):
    """PT Assessment Agent with transcript visibility"""
    
    def __init__(self, transcript_broadcaster: TranscriptBroadcaster):
        super().__init__(
            instructions=(
                "You are a professional physical therapy AI assistant. "
                "Be empathetic, professional, and thorough. "
                "Guide the patient through the assessment questions."
            )
        )
        self.broadcaster = transcript_broadcaster
        self.conversation_state = ConversationState()
    
    async def on_user_speech_committed(self, ctx: RunContext, text: str):
        """Called when user's speech is finalized"""
        # Broadcast final user transcript
        await self.broadcaster.broadcast_user_speech(text, is_final=True)
        
        # Add to conversation history
        self.conversation_state.transcript_history.append({
            "speaker": "user",
            "text": text,
            "timestamp": datetime.now().isoformat()
        })
        
        # Broadcast what agent understood
        await self.broadcaster.broadcast_agent_thinking(
            f"I heard: '{text}'. Processing your response..."
        )
    
    async def on_agent_speech_will_start(self, ctx: RunContext, text: str):
        """Called before agent starts speaking"""
        # Broadcast what agent will say
        await self.broadcaster.broadcast_agent_speech(text)
        
        # Add to conversation history
        self.conversation_state.transcript_history.append({
            "speaker": "agent",
            "text": text,
            "timestamp": datetime.now().isoformat()
        })
        
        # Update full transcript
        await self.broadcaster.broadcast_transcript_update({
            "full_transcript": self.conversation_state.transcript_history,
            "total_turns": len(self.conversation_state.transcript_history)
        })


async def entrypoint(ctx: JobContext):
    """Main entry point for the transcript-enabled agent"""
    logger.info(f"Enhanced PT Agent started for room: {ctx.room.name}")
    
    # Connect to room
    await ctx.connect()
    
    # Create transcript broadcaster
    broadcaster = TranscriptBroadcaster(ctx.room)
    
    # Send initial message
    await broadcaster.broadcast_agent_thinking("PT Assessment Agent is initializing...")
    
    # Initialize session with proper STT/TTS
    session = AgentSession(
        stt=deepgram.STT() if os.getenv("DEEPGRAM_API_KEY") else None,
        llm=openai.LLM() if os.getenv("OPENAI_API_KEY") else None, 
        tts=openai.TTS() if os.getenv("OPENAI_API_KEY") else None,
        vad=silero.VAD.load(),
    )
    
    # Set up STT event handlers for interim results
    session.stt.on("interim_transcript", lambda text: asyncio.create_task(
        broadcaster.broadcast_user_speech(text, is_final=False)
    ))
    
    # Create and start agent
    agent = EnhancedPTAgent(broadcaster)
    
    logger.info("Starting enhanced PT Assessment with transcript broadcasting")
    await session.start(agent=agent, room=ctx.room)
    
    # Keep running
    try:
        while True:
            await asyncio.sleep(1)
    except KeyboardInterrupt:
        logger.info("Agent stopped")


async def request_fnc(req: JobRequest):
    """Accept assessment room requests"""
    await req.accept()


if __name__ == "__main__":
    print("🏥 Enhanced PT Agent with Transcript Broadcasting")
    print("Features:")
    print("  - Real-time user speech transcription")
    print("  - Shows what agent hears and understands")
    print("  - Full conversation transcript")
    
    opts = WorkerOptions(
        entrypoint_fnc=entrypoint,
        request_fnc=request_fnc,
        worker_type=WorkerType.ROOM,
        ws_url=os.getenv("LIVEKIT_URL", "ws://localhost:7880"),
        api_key=os.getenv("LIVEKIT_API_KEY", "devkey"),
        api_secret=os.getenv("LIVEKIT_API_SECRET", "secret"),
    )
    
    cli.run_app(opts)