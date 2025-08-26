#!/usr/bin/env python3
"""
Tara Orpheus Physical Therapy Assessment Agent
Combines PT assessment logic with Tara's expressive voice capabilities
"""

import logging
import json
import os
from typing import Annotated
from dotenv import load_dotenv
from livekit.agents import (
    AutoSubscribe,
    JobContext,
    JobRequest,
    JobProcess,
    WorkerOptions,
    cli,
    llm,
)
from livekit.agents.pipeline import AgentCallContext, VoicePipelineAgent
from livekit.plugins import silero, openai, turn_detector

# Import our enhanced TTS and STT
from piper_tts import TTS as PiperTTS
from tara_stt import STT

load_dotenv(dotenv_path=".env.local")

logger = logging.getLogger("tara-pt-agent")
logger.setLevel(logging.INFO)

# PT Assessment questions from original agent
ASSESSMENT_QUESTIONS = [
    {
        "id": 1,
        "question": "Hello! I'm Tara, your AI Physical Therapy Assistant. <giggle> What brings you here today? What symptoms or pain are you experiencing?",
        "category": "chief_complaint",
    },
    {
        "id": 2,
        "question": "Can you describe where exactly you're feeling pain or discomfort?",
        "category": "pain_location",
    },
    {
        "id": 3,
        "question": "On a scale of 1 to 10, how would you rate your pain right now?",
        "category": "pain_level",
    },
    {
        "id": 4,
        "question": "How long have you been experiencing this issue?",
        "category": "duration",
    },
    {
        "id": 5,
        "question": "What activities or movements make the pain worse?",
        "category": "aggravating_factors",
    },
]

def prewarm(proc: JobProcess):
    """Preload models and resources"""
    proc.userdata["vad"] = silero.VAD.load()
    logger.info("Prewarmed VAD model")


async def request_fnc(req: JobRequest):
    """Filter job requests to only accept pt_assessment rooms"""
    logger.info("=== JOB REQUEST RECEIVED ===")
    logger.info(f"Room name: {req.room.name}")
    logger.info(f"Room metadata: {req.room.metadata}")
    
    # Parse room metadata
    try:
        if req.room.metadata:
            metadata = json.loads(req.room.metadata)
            logger.info(f"Parsed metadata: {metadata}")
            
            # Check if this room wants a PT assessment agent
            if "agent_request" in metadata:
                agent_request = metadata["agent_request"]
                logger.info(f"Agent request found: {agent_request}")
                
                # Check if pt_assessment is in the requested agents
                if "agents" in agent_request and "pt_assessment" in agent_request["agents"]:
                    logger.info("✅ ACCEPTING job - pt_assessment found in agents list")
                    await req.accept()
                    return
                    
    except json.JSONDecodeError as e:
        logger.error(f"Failed to parse room metadata: {e}")
    except Exception as e:
        logger.error(f"Error processing job request: {e}")
    
    logger.info("❌ REJECTING job - not a pt_assessment room")
    await req.reject()


async def entrypoint(ctx: JobContext):
    """Main entry point for the Tara PT Assessment agent"""
    
    # Create the chat context with PT-specific personality
    initial_ctx = llm.ChatContext().append(
        role="system",
        text=(
            """You are Tara, a conversational AI Physical Therapy Assistant designed to be engaging, 
            empathetic, and human-like in your responses. You conduct physical therapy assessments while 
            being warm and professional. Keep your responses limited to a sentence or two.

            You express emotions using these text-based tags (DO NOT use emojis):
            * <giggle> - lighthearted amusement, nervous chuckle
            * <laugh> - genuine laughter, something truly funny
            * <chuckle> - quiet or suppressed laugh
            * <sigh> - disappointment, relief, weariness, or sadness
            * <cough> - clear throat, nervousness, or discomfort
            * <gasp> - surprise, shock, or being out of breath

            Your goal is to guide patients through the PT assessment while being empathetic and professional.
            Use the emotion tags naturally within your responses to sound more human-like.
            
            Assessment Process:
            1. Greet warmly and ask about their main complaint
            2. Get specific about pain location 
            3. Assess pain severity (1-10 scale)
            4. Understand timeline/duration
            5. Identify aggravating factors
            
            Be encouraging and supportive throughout the assessment. <giggle>
            """
        ),
    )

    logger.info(f"Connecting to room {ctx.room.name}")
    await ctx.connect(auto_subscribe=AutoSubscribe.AUDIO_ONLY)

    # Wait for the first participant to connect
    participant = await ctx.wait_for_participant()
    logger.info(f"Starting Tara PT Assessment for participant {participant.identity}")

    # Send initial data messages for UI integration
    await ctx.room.local_participant.publish_data(
        json.dumps({
            "type": "agent_ready",
            "message": "Tara PT Assessment Agent is ready"
        }).encode('utf-8'),
        reliable=True
    )
    
    await ctx.room.local_participant.publish_data(
        json.dumps({
            "type": "assessment_started",
            "mode": "Tara AI Agent",
            "total_questions": len(ASSESSMENT_QUESTIONS)
        }).encode('utf-8'),
        reliable=True
    )

    # Configure the voice pipeline components
    
    # 1) Speech-to-Text with Faster Whisper (local)
    stt_plugin = STT.with_faster_whisper(
        model="Systran/faster-distil-whisper-large-v3",
        base_url="http://localhost:8000/v1",
        api_key="not-needed"
    )

    # 2) Language Model from Ollama (local)
    llm_plugin = openai.LLM(
        base_url="http://localhost:11434/v1",
        api_key="not-needed",
        model=os.getenv("OLLAMA_MODEL", "llama3.2:latest"),
    )

    # 3) Text-to-Speech using Piper TTS (local, ultra-fast)
    tts_plugin = PiperTTS(
        voice="en_US-amy-medium",
        length_scale=0.95,  # Slightly faster for responsiveness
        host="localhost",
        port=10200
    )

    # 4) Create a VoicePipelineAgent with all local components
    agent = VoicePipelineAgent(
        vad=ctx.proc.userdata["vad"],  # Voice Activity Detection from prewarm
        stt=stt_plugin,               # Faster Whisper STT
        llm=llm_plugin,               # Ollama LLM
        tts=tts_plugin,               # Piper TTS
        chat_ctx=initial_ctx,         # PT Assessment context
        turn_detector=turn_detector.EOUModel(),  # End-of-utterance detection
    )

    # Start the voice assistant
    agent.start(ctx.room, participant)
    
    # Send first question as data message for UI
    first_question = ASSESSMENT_QUESTIONS[0]
    await ctx.room.local_participant.publish_data(
        json.dumps({
            "type": "current_question", 
            "question": first_question["question"],
            "category": first_question["category"],
            "question_id": first_question["id"]
        }).encode('utf-8'),
        reliable=True
    )
    
    # Greet the patient with Tara's expressive voice
    await agent.say(first_question["question"])
    
    logger.info("Tara PT Assessment session started successfully")


if __name__ == "__main__":
    # Set memory limits for AI models
    os.environ["LIVEKIT_WORKER_MEMORY_WARN_MB"] = "4000"  # 4GB warning
    os.environ["LIVEKIT_WORKER_MEMORY_LIMIT_MB"] = "5120"  # 5GB limit
    
    cli.run_app(
        WorkerOptions(
            entrypoint_fnc=entrypoint,
            request_fnc=request_fnc,
            prewarm_fnc=prewarm,
        ),
    )