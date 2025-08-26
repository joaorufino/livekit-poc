#!/usr/bin/env python3
"""
Clean Person/Patient Agent
Inherits from BaseAgent to eliminate duplication
"""

import asyncio
import json
import random
from typing import Dict, Any
from datetime import datetime
from dataclasses import dataclass

import logging
from livekit.agents import llm, cli, WorkerOptions, WorkerType, Agent
from base_agent import BaseAgent, create_agent_factory
from prompts import get_person_agent_prompt, get_person_agent_instructions

# Set up logging
logger = logging.getLogger("person-agent")


@dataclass
class PatientProfile:
    """Patient profile for person agent"""
    name: str
    age: int
    complaint: str
    location: str
    pain_level: str
    duration: str
    aggravating: str
    personality: str


class PersonAgent(BaseAgent):
    """Person/Patient Agent"""
    
    def __init__(self, agent_name: str, config: Dict[str, Any] = None):
        super().__init__(agent_name, config)
        self.patient_profile = self._select_patient_profile()
        
        # Override default config for person agent
        self.default_config.update({
            "voice": "en_US-amy-medium",
            "length_scale": 1.0
        })
    
    def _select_patient_profile(self) -> PatientProfile:
        """Select a random patient profile"""
        profiles = [
            PatientProfile(
                name="John", age=45,
                complaint="lower back pain",
                location="lower back, sometimes radiating to my left leg",
                pain_level="about a 6 or 7",
                duration="about 2 weeks now",
                aggravating="sitting for long periods and bending forward",
                personality="straightforward, matter-of-fact"
            ),
            PatientProfile(
                name="Sarah", age=28,
                complaint="shoulder pain from a sports injury",
                location="right shoulder, especially when I lift my arm",
                pain_level="it varies, maybe a 5 most of the time but 8 when I move it wrong",
                duration="since last weekend, so about 5 days",
                aggravating="reaching overhead or behind my back",
                personality="anxious, worried about recovery time"
            ),
            PatientProfile(
                name="Robert", age=62,
                complaint="knee pain and stiffness",
                location="both knees but the right one is worse",
                pain_level="usually around 4 but can spike to 7",
                duration="oh, it's been months, maybe 6 months getting gradually worse",
                aggravating="stairs are the worst, also standing up after sitting",
                personality="friendly, talkative, shares extra details"
            )
        ]
        return random.choice(profiles)
    
    async def initialize_agent(self) -> Agent:
        """Initialize person agent with patient profile"""
        # Convert PatientProfile to dict for prompt generation
        profile_dict = {
            'name': self.patient_profile.name,
            'age': self.patient_profile.age,
            'complaint': self.patient_profile.complaint,
            'location': self.patient_profile.location,
            'pain_level': self.patient_profile.pain_level,
            'duration': self.patient_profile.duration,
            'aggravating': self.patient_profile.aggravating,
            'personality': self.patient_profile.personality
        }
        
        system_prompt = get_person_agent_prompt(profile_dict)
        instructions = get_person_agent_instructions(profile_dict)
        
        initial_ctx = llm.ChatContext()
        initial_ctx.add_message(role="system", content=system_prompt)
        
        self.agent = Agent(
            instructions=instructions,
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
            
            if message_type == "assessment_agent_response":
                response_text = message.get('text', '')
                logger.info(f"🏥 Assessment agent says: {response_text}")
                
        except Exception as e:
            logger.error(f"Error processing data message: {e}")
    
    async def setup_event_handlers(self) -> None:
        """Set up event handlers for person agent"""
        if not self.session:
            return
            
        @self.session.on("conversation_item_added")
        def on_conversation_item(event):
            role = getattr(event.item, 'role', 'unknown')
            content = getattr(event.item, 'content', '')
            
            content_text = self._extract_content_text(content)
            
            if role == "assistant":
                logger.info(f"💬 PATIENT ({self.patient_profile.name}): {content_text}")
                asyncio.create_task(self._publish_patient_speech(content_text))
            elif role == "user":
                logger.info(f"🩺 THERAPIST (heard): {content_text}")
        
        @self.session.on("user_input_transcribed")
        def on_user_input(event):
            transcript = getattr(event, 'transcript', str(event))
            is_final = getattr(event, 'is_final', True)
            logger.info(f"🎤 THERAPIST: {transcript} {'[FINAL]' if is_final else '[INTERIM]'}")
            
            asyncio.create_task(self._publish_therapist_speech(transcript, is_final))
    
    async def _publish_patient_speech(self, text: str):
        """Publish patient speech to room"""
        await self.publish_to_transcripts("patient_speech", text, speaker=self.patient_profile.name)
        
        # Send to assessment agent for coordination
        await self.publish_to_agent_communication("person_agent_response", text=text, patient_name=self.patient_profile.name)
    
    async def _publish_therapist_speech(self, transcript: str, is_final: bool):
        """Publish therapist speech to room"""
        await self.publish_to_transcripts("therapist_speech", transcript, is_final=is_final)
    
    async def _add_agent_specific_data(self, message: Dict[str, Any]):
        """Add person agent specific data to ready message"""
        profile = self.patient_profile
        message.update({
            "patient_name": profile.name,
            "patient_profile": {
                "name": profile.name,
                "age": profile.age,
                "complaint": profile.complaint,
                "location": profile.location,
                "pain_level": profile.pain_level,
                "duration": profile.duration,
                "aggravating": profile.aggravating,
                "personality": profile.personality
            }
        })


# Create the agent using the factory
entrypoint, request_fnc, prewarm = create_agent_factory(
    "person_agent", 
    PersonAgent,
    {
        "voice": "en_US-amy-medium",
        "length_scale": 1.0
    }
)


if __name__ == "__main__":
    # CLI for testing
    import os
    
    # Set environment variables for memory management
    os.environ["LIVEKIT_WORKER_MEMORY_WARN_MB"] = "4000"
    os.environ["LIVEKIT_WORKER_MEMORY_LIMIT_MB"] = "5120"
    
    # Set agent name for LiveKit
    os.environ["AGENT_NAME"] = "person_agent"
    
    print(f"🚀 Starting Person Agent Worker")
    print(f"   Agent Name: person_agent")
    print(f"   Port: 8082")
    print(f"   Waiting for LiveKit job requests...")
    print("")
    
    cli.run_app(
        WorkerOptions(
            entrypoint_fnc=entrypoint,
            request_fnc=request_fnc,
            prewarm_fnc=prewarm,
            worker_type=WorkerType.ROOM,
            port=8082,  # Different port from PT assessment agent
        ),
    )
