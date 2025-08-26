#!/usr/bin/env python3
"""
Clean PT Assessment Agent
Inherits from BaseAgent to eliminate duplication
"""

import asyncio
import json
from typing import Dict, Any
from datetime import datetime

import logging
from livekit.agents import llm, cli, WorkerOptions, WorkerType, Agent
from base_agent import BaseAgent, create_agent_factory
from prompts import PT_SYSTEM_PROMPT, PT_AGENT_INSTRUCTIONS

# Set up logging
logger = logging.getLogger("pt-assessment")


class PTAssessmentAgent(BaseAgent):
    """Physical Therapy Assessment Agent"""
    
    def __init__(self, agent_name: str, config: Dict[str, Any] = None):
        super().__init__(agent_name, config)
        self.assessment_responses = []
        self.current_question_index = 0
        
        # Override default config for PT assessment
        self.default_config.update({
            "voice": "en_US-lessac-medium",
            "length_scale": 0.95
        })
    
    async def initialize_agent(self) -> Agent:
        """Initialize PT assessment agent"""
        initial_ctx = llm.ChatContext()
        initial_ctx.add_message(role="system", content=PT_SYSTEM_PROMPT)
        
        self.agent = Agent(
            instructions=PT_AGENT_INSTRUCTIONS,
            chat_ctx=initial_ctx,
        )
        
        return self.agent
    
    async def handle_data_message(self, data_packet) -> None:
        """Handle data messages from other agents"""
        try:
            data = data_packet.data
            topic = getattr(data_packet, 'topic', None)
            
            if topic != "agent-communication":
                return
                
            message = json.loads(data.decode())
            message_type = message.get("type", "")
            
            if message_type == "person_agent_ready":
                patient_name = message.get('patient_name', 'Unknown')
                patient_profile = message.get('patient_profile', {})
                logger.info(f"🧑 Person agent is ready: {patient_name}")
                
                # Greet the patient
                await self._greet_patient(patient_name, patient_profile)
                
        except Exception as e:
            logger.error(f"Error processing data message: {e}")
    
    async def _greet_patient(self, patient_name: str, patient_profile: dict):
        """Greet the patient when they join"""
        greeting = f"Hello {patient_name}! Welcome to your physical therapy assessment. I see you're here for {patient_profile.get('complaint', 'your condition')}. How are you feeling today?"
        
        if self.session and hasattr(self.session, 'say'):
            await self.session.say(greeting)
            logger.info(f"🏥 Greeting patient: {greeting}")
    
    async def setup_event_handlers(self) -> None:
        """Set up event handlers for PT assessment agent"""
        if not self.session:
            return
            
        @self.session.on("conversation_item_added")
        def on_conversation_item(event):
            role = getattr(event.item, 'role', 'unknown')
            content = getattr(event.item, 'content', '')
            
            content_text = self._extract_content_text(content)
            
            if role == "assistant":
                logger.info(f"🤖 AGENT: {content_text}")
                asyncio.create_task(self._publish_agent_speech(content_text))
            elif role == "user":
                logger.info(f"💬 USER: {content_text}")
        
        @self.session.on("user_input_transcribed")
        def on_user_input(event):
            transcript = getattr(event, 'transcript', str(event))
            is_final = getattr(event, 'is_final', True)
            logger.info(f"🎤 USER: {transcript} {'[FINAL]' if is_final else '[INTERIM]'}")
            
            asyncio.create_task(self._publish_user_speech(transcript, is_final))
    
    async def _publish_agent_speech(self, text: str):
        """Publish agent speech to room"""
        await self.publish_to_transcripts("agent_speech", text)
        
        # Send to person agent for coordination
        await self.publish_to_agent_communication("assessment_agent_response", text=text)
    
    async def _publish_user_speech(self, transcript: str, is_final: bool):
        """Publish user speech to room"""
        await self.publish_to_transcripts("user_speech", transcript, is_final=is_final)
    
    async def _add_agent_specific_data(self, message: Dict[str, Any]):
        """Add PT assessment specific data to ready message"""
        message.update({
            "message": "PT Assessment Agent is ready",
            "mode": "AI Agent"
        })


# Create the agent using the factory
entrypoint, request_fnc, prewarm = create_agent_factory(
    "pt_assessment", 
    PTAssessmentAgent,
    {
        "voice": "en_US-lessac-medium",
        "length_scale": 0.95
    }
)


if __name__ == "__main__":
    # CLI for testing
    import os
    
    # Set environment variables for memory management
    os.environ["LIVEKIT_WORKER_MEMORY_WARN_MB"] = "4000"
    os.environ["LIVEKIT_WORKER_MEMORY_LIMIT_MB"] = "5120"
    
    # Set agent name for LiveKit
    os.environ["AGENT_NAME"] = "pt_assessment"
    
    print(f"🚀 Starting PT Assessment Agent Worker")
    print(f"   Agent Name: pt_assessment")
    print(f"   Port: 8081")
    print(f"   Waiting for LiveKit job requests...")
    print("")
    
    cli.run_app(
        WorkerOptions(
            entrypoint_fnc=entrypoint,
            request_fnc=request_fnc,
            prewarm_fnc=prewarm,
            worker_type=WorkerType.ROOM,
            port=8081,  # Different port from person agent
        ),
    )
