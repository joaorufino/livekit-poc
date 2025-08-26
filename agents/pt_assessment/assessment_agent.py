#!/usr/bin/env python3
"""
Enhanced PT Assessment Agent with LiveKit Integration
Uses advanced conversational AI for medical assessment
"""

import asyncio
import json
from typing import Dict, Any, List, Optional
from dataclasses import dataclass, field
from datetime import datetime
import sys
import os

# Add parent directory to path
sys.path.append(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

from base.agent import BaseAgent, AgentConfig, SessionState
from livekit.agents import (
    JobContext,
    AutoSubscribe,
    llm,
    stt,
    tts,
)
from livekit.agents.voice_assistant import VoiceAssistant
from livekit.plugins import openai, silero, deepgram
from livekit import rtc
import structlog


@dataclass
class AssessmentQuestion:
    """Represents an assessment question"""
    id: int
    category: str
    question: str
    follow_ups: List[str] = field(default_factory=list)
    validation: Optional[Dict[str, Any]] = None
    required: bool = True


@dataclass
class AssessmentResponse:
    """Stores patient response to a question"""
    question_id: int
    category: str
    response: str
    timestamp: datetime
    confidence: float = 1.0
    validated: bool = False
    notes: Optional[str] = None


@dataclass
class AssessmentReport:
    """Final assessment report"""
    patient_id: str
    session_id: str
    completed_at: datetime
    responses: List[AssessmentResponse]
    chief_complaint: str
    pain_locations: List[str]
    pain_level: int
    duration: str
    aggravating_factors: List[str]
    relieving_factors: List[str]
    medical_history: Dict[str, Any]
    medications: List[str]
    treatment_goals: List[str]
    recommendations: List[str]
    risk_flags: List[str]
    therapist_notes: str


class PTAssessmentAgent(BaseAgent):
    """
    Advanced PT Assessment Agent
    Conducts intelligent medical interviews with context awareness
    """
    
    # Assessment flow
    ASSESSMENT_FLOW = [
        AssessmentQuestion(
            id=1,
            category="greeting",
            question="Hello! I'm your AI Physical Therapy Assistant. I'll be conducting your initial assessment today. First, could you tell me your name and what brings you here?",
            follow_ups=["Could you tell me more about that?", "When did this start?"]
        ),
        AssessmentQuestion(
            id=2,
            category="pain_location",
            question="Can you point to or describe exactly where you're experiencing pain or discomfort?",
            follow_ups=["Does the pain radiate anywhere else?", "Is it on one side or both?"],
            validation={"type": "body_part"}
        ),
        AssessmentQuestion(
            id=3,
            category="pain_characteristics",
            question="How would you describe the pain? Is it sharp, dull, burning, or throbbing?",
            follow_ups=["Is it constant or does it come and go?", "Does it wake you up at night?"]
        ),
        AssessmentQuestion(
            id=4,
            category="pain_level",
            question="On a scale of 0 to 10, with 0 being no pain and 10 being the worst imaginable, how would you rate your pain right now?",
            validation={"type": "number", "min": 0, "max": 10}
        ),
        AssessmentQuestion(
            id=5,
            category="pain_level_variation",
            question="What's the best and worst your pain has been in the past week?",
            follow_ups=["What time of day is it usually worst?"]
        ),
        AssessmentQuestion(
            id=6,
            category="duration",
            question="How long have you been experiencing this issue?",
            follow_ups=["Was there a specific incident that triggered it?", "Has it been getting better, worse, or staying the same?"]
        ),
        AssessmentQuestion(
            id=7,
            category="aggravating_factors",
            question="What activities or movements make your pain worse?",
            follow_ups=["How about sitting, standing, or walking?", "Does it hurt more with specific positions?"]
        ),
        AssessmentQuestion(
            id=8,
            category="relieving_factors",
            question="What, if anything, helps relieve your pain?",
            follow_ups=["Have you tried ice or heat?", "Does rest help?", "Any positions that feel better?"]
        ),
        AssessmentQuestion(
            id=9,
            category="functional_limitations",
            question="How is this affecting your daily activities?",
            follow_ups=["Can you work normally?", "How's your sleep?", "Can you exercise?"]
        ),
        AssessmentQuestion(
            id=10,
            category="medical_history",
            question="Have you had any previous injuries, surgeries, or medical conditions in this area?",
            follow_ups=["Any other health conditions I should know about?", "Do you have diabetes, heart disease, or arthritis?"]
        ),
        AssessmentQuestion(
            id=11,
            category="medications",
            question="Are you currently taking any medications, including over-the-counter pain relievers?",
            follow_ups=["How often do you take them?", "Do they help?", "Any side effects?"]
        ),
        AssessmentQuestion(
            id=12,
            category="previous_treatment",
            question="Have you tried physical therapy or other treatments for this issue before?",
            follow_ups=["What worked?", "What didn't work?", "Why did you stop?"]
        ),
        AssessmentQuestion(
            id=13,
            category="imaging",
            question="Have you had any X-rays, MRIs, or other imaging done recently?",
            follow_ups=["What did they show?", "Do you have the reports?"]
        ),
        AssessmentQuestion(
            id=14,
            category="goals",
            question="What are your main goals for physical therapy? What would you like to be able to do again?",
            follow_ups=["Any specific activities you want to return to?", "What's most important to you?"]
        ),
        AssessmentQuestion(
            id=15,
            category="concerns",
            question="Do you have any concerns or questions before we develop your treatment plan?",
            follow_ups=["Anything else you think I should know?"]
        )
    ]
    
    # Red flags that require immediate attention
    RED_FLAGS = [
        "chest pain", "shortness of breath", "numbness", "tingling", 
        "loss of bowel", "loss of bladder", "severe headache", "dizziness",
        "fever", "unexplained weight loss", "night sweats", "trauma"
    ]
    
    def __init__(self):
        config = AgentConfig(
            name="pt_assessment",
            version="2.0.0",
            capabilities=[
                "medical_interview",
                "pain_assessment",
                "risk_screening",
                "treatment_planning",
                "report_generation"
            ]
        )
        super().__init__(config)
        
        self.current_question_index = 0
        self.responses: List[AssessmentResponse] = []
        self.voice_assistant: Optional[VoiceAssistant] = None
        self.assessment_complete = False
        self.follow_up_mode = False
        self.context_buffer = []
        
    async def on_session_start(self, ctx: JobContext):
        """Initialize PT assessment session"""
        self.logger.info("pt_assessment_session_start", room=ctx.job.room.name)
        
        # Initialize voice assistant with medical-optimized settings
        initial_ctx = llm.ChatContext().append(
            role="system",
            text="""You are an experienced AI Physical Therapist conducting an initial assessment. 
            You should:
            1. Be empathetic and professional
            2. Listen carefully to patient responses
            3. Ask clarifying follow-up questions when needed
            4. Identify red flags that need immediate attention
            5. Build rapport while gathering clinical information
            6. Use medical terminology appropriately but explain when needed
            7. Validate patient concerns and experiences
            
            Your goal is to gather comprehensive information for treatment planning."""
        )
        
        # Configure voice assistant
        self.voice_assistant = VoiceAssistant(
            vad=silero.VAD.load(),
            stt=deepgram.STT(),
            llm=openai.LLM(),
            tts=openai.TTS(),
            chat_ctx=initial_ctx,
            allow_interruptions=True,
            interrupt_speech_duration=0.5,
        )
        
        # Start voice assistant
        self.voice_assistant.start(ctx.room)
        
        # Subscribe to transcription events
        @self.voice_assistant.on("user_speech_committed")
        async def on_user_speech(message: llm.ChatMessage):
            await self.process_patient_response(message.content)
        
        # Start assessment
        await asyncio.sleep(1)  # Brief pause
        await self.ask_current_question()
    
    async def ask_current_question(self):
        """Ask the current assessment question"""
        if self.current_question_index >= len(self.ASSESSMENT_FLOW):
            await self.complete_assessment()
            return
        
        question = self.ASSESSMENT_FLOW[self.current_question_index]
        
        # Check if we should ask follow-ups
        if self.follow_up_mode and question.follow_ups:
            # Ask a relevant follow-up
            follow_up = self._select_follow_up(question)
            if follow_up:
                await self.voice_assistant.say(follow_up)
                return
        
        # Ask main question
        await self.voice_assistant.say(question.question)
        
        # Broadcast question event
        await self.broadcast_event("question_asked", {
            "question_id": question.id,
            "category": question.category,
            "question": question.question
        })
    
    async def process_patient_response(self, response_text: str):
        """Process and analyze patient response"""
        if not response_text or self.assessment_complete:
            return
        
        current_question = self.ASSESSMENT_FLOW[self.current_question_index]
        
        # Check for red flags
        red_flags = self._check_red_flags(response_text)
        if red_flags:
            await self._handle_red_flags(red_flags)
        
        # Validate response if needed
        validation_result = self._validate_response(response_text, current_question)
        
        # Store response
        assessment_response = AssessmentResponse(
            question_id=current_question.id,
            category=current_question.category,
            response=response_text,
            timestamp=datetime.utcnow(),
            validated=validation_result["valid"],
            notes=validation_result.get("notes")
        )
        self.responses.append(assessment_response)
        
        # Update context
        self.context_buffer.append({
            "category": current_question.category,
            "response": response_text
        })
        
        # Broadcast response event
        await self.broadcast_event("response_received", {
            "question_id": current_question.id,
            "category": current_question.category,
            "response": response_text,
            "red_flags": red_flags
        })
        
        # Determine if we need follow-ups
        if self._needs_follow_up(response_text, current_question):
            self.follow_up_mode = True
            await self.ask_current_question()
        else:
            # Move to next question
            self.follow_up_mode = False
            self.current_question_index += 1
            await asyncio.sleep(0.5)  # Natural pause
            await self.ask_current_question()
    
    def _check_red_flags(self, text: str) -> List[str]:
        """Check for medical red flags in patient response"""
        text_lower = text.lower()
        found_flags = []
        
        for flag in self.RED_FLAGS:
            if flag in text_lower:
                found_flags.append(flag)
        
        return found_flags
    
    async def _handle_red_flags(self, flags: List[str]):
        """Handle identified red flags"""
        self.logger.warning("red_flags_detected", flags=flags)
        
        # Store in session metadata
        if self.session_state:
            self.session_state.metadata["red_flags"] = flags
        
        # Notify immediately
        await self.voice_assistant.say(
            "I'm noticing some concerning symptoms you mentioned. "
            "I'll make sure to flag these for your therapist to review immediately."
        )
        
        # Broadcast alert
        await self.broadcast_event("red_flag_alert", {
            "flags": flags,
            "timestamp": datetime.utcnow().isoformat()
        })
    
    def _validate_response(self, response: str, question: AssessmentQuestion) -> Dict[str, Any]:
        """Validate patient response based on question requirements"""
        result = {"valid": True, "notes": None}
        
        if not question.validation:
            return result
        
        val_type = question.validation.get("type")
        
        if val_type == "number":
            # Extract number from response
            import re
            numbers = re.findall(r'\d+', response)
            if numbers:
                value = int(numbers[0])
                min_val = question.validation.get("min", 0)
                max_val = question.validation.get("max", 10)
                
                if min_val <= value <= max_val:
                    result["valid"] = True
                    result["value"] = value
                else:
                    result["valid"] = False
                    result["notes"] = f"Value {value} outside range {min_val}-{max_val}"
            else:
                result["valid"] = False
                result["notes"] = "No numeric value found"
        
        elif val_type == "body_part":
            # Check for valid body part mentions
            body_parts = ["head", "neck", "shoulder", "arm", "elbow", "wrist", "hand",
                         "back", "chest", "hip", "knee", "ankle", "foot", "leg"]
            response_lower = response.lower()
            found_parts = [part for part in body_parts if part in response_lower]
            
            if found_parts:
                result["valid"] = True
                result["body_parts"] = found_parts
            else:
                result["valid"] = False
                result["notes"] = "No specific body part mentioned"
        
        return result
    
    def _needs_follow_up(self, response: str, question: AssessmentQuestion) -> bool:
        """Determine if follow-up questions are needed"""
        # Short or vague responses need follow-up
        if len(response.split()) < 5:
            return True
        
        # Certain categories always benefit from follow-ups
        if question.category in ["pain_location", "medical_history", "medications"]:
            return not self.follow_up_mode  # Ask once
        
        # Check for uncertainty markers
        uncertainty_markers = ["maybe", "not sure", "i think", "possibly", "sometimes"]
        response_lower = response.lower()
        
        return any(marker in response_lower for marker in uncertainty_markers)
    
    def _select_follow_up(self, question: AssessmentQuestion) -> Optional[str]:
        """Select appropriate follow-up question"""
        if not question.follow_ups:
            return None
        
        # Simple selection - could be made smarter with context
        return question.follow_ups[0] if not self.follow_up_mode else None
    
    async def complete_assessment(self):
        """Complete the assessment and generate report"""
        self.assessment_complete = True
        
        # Generate assessment report
        report = self._generate_report()
        
        # Store report
        if self.redis_client and self.session_state:
            report_key = f"assessment:report:{self.session_state.session_id}"
            await self.redis_client.setex(
                report_key,
                86400,  # 24 hour TTL
                json.dumps(report, default=str)
            )
        
        # Provide summary to patient
        summary = self._generate_patient_summary(report)
        await self.voice_assistant.say(summary)
        
        # Broadcast completion
        await self.broadcast_event("assessment_complete", {
            "session_id": self.session_state.session_id,
            "duration_minutes": len(self.responses),
            "report_id": report_key if self.redis_client else None
        })
        
        self.logger.info("assessment_completed", 
                        session_id=self.session_state.session_id,
                        questions_answered=len(self.responses))
    
    def _generate_report(self) -> Dict[str, Any]:
        """Generate comprehensive assessment report"""
        # Extract key information from responses
        report_data = {
            "patient_id": self.session_state.participant_id if self.session_state else "unknown",
            "session_id": self.session_state.session_id if self.session_state else "unknown",
            "completed_at": datetime.utcnow().isoformat(),
            "responses": [
                {
                    "question_id": r.question_id,
                    "category": r.category,
                    "response": r.response,
                    "timestamp": r.timestamp.isoformat()
                }
                for r in self.responses
            ],
            "analysis": self._analyze_responses(),
            "recommendations": self._generate_recommendations(),
            "risk_assessment": self._assess_risk_level(),
            "treatment_plan_suggestions": self._suggest_treatment_plan()
        }
        
        return report_data
    
    def _analyze_responses(self) -> Dict[str, Any]:
        """Analyze collected responses for patterns and insights"""
        analysis = {
            "chief_complaint": "",
            "pain_characteristics": {},
            "functional_impact": "",
            "chronicity": "",
            "previous_treatments": []
        }
        
        for response in self.responses:
            if response.category == "greeting":
                analysis["chief_complaint"] = response.response
            elif response.category == "pain_level":
                # Extract pain score
                import re
                numbers = re.findall(r'\d+', response.response)
                if numbers:
                    analysis["pain_characteristics"]["current_level"] = int(numbers[0])
            elif response.category == "duration":
                analysis["chronicity"] = response.response
            elif response.category == "previous_treatment":
                analysis["previous_treatments"].append(response.response)
        
        return analysis
    
    def _generate_recommendations(self) -> List[str]:
        """Generate treatment recommendations based on assessment"""
        recommendations = []
        
        # Analyze pain level
        pain_responses = [r for r in self.responses if r.category == "pain_level"]
        if pain_responses:
            import re
            for resp in pain_responses:
                numbers = re.findall(r'\d+', resp.response)
                if numbers and int(numbers[0]) >= 7:
                    recommendations.append("Consider pain management strategies as priority")
                    break
        
        # Check for chronic condition
        duration_responses = [r for r in self.responses if r.category == "duration"]
        for resp in duration_responses:
            if any(word in resp.response.lower() for word in ["months", "years", "chronic"]):
                recommendations.append("Develop long-term management plan for chronic condition")
                break
        
        # Functional limitations
        functional_responses = [r for r in self.responses if r.category == "functional_limitations"]
        if functional_responses:
            recommendations.append("Focus on functional restoration and activity modification")
        
        # Default recommendations
        if not recommendations:
            recommendations = [
                "Begin with comprehensive physical examination",
                "Establish baseline measurements",
                "Develop individualized treatment plan"
            ]
        
        return recommendations
    
    def _assess_risk_level(self) -> str:
        """Assess overall risk level based on responses"""
        risk_score = 0
        
        # Check red flags
        if self.session_state and "red_flags" in self.session_state.metadata:
            risk_score += len(self.session_state.metadata["red_flags"]) * 3
        
        # Check pain level
        for response in self.responses:
            if response.category == "pain_level":
                import re
                numbers = re.findall(r'\d+', response.response)
                if numbers:
                    pain_level = int(numbers[0])
                    if pain_level >= 8:
                        risk_score += 2
                    elif pain_level >= 6:
                        risk_score += 1
        
        # Determine risk level
        if risk_score >= 5:
            return "HIGH - Requires immediate clinical review"
        elif risk_score >= 3:
            return "MODERATE - Monitor closely"
        else:
            return "LOW - Standard treatment appropriate"
    
    def _suggest_treatment_plan(self) -> Dict[str, Any]:
        """Suggest initial treatment plan based on assessment"""
        return {
            "initial_phase": {
                "duration": "2-4 weeks",
                "frequency": "2-3x per week",
                "focus": ["Pain reduction", "Range of motion", "Education"]
            },
            "progression_phase": {
                "duration": "4-8 weeks",
                "frequency": "2x per week",
                "focus": ["Strengthening", "Functional training", "Activity progression"]
            },
            "maintenance_phase": {
                "duration": "Ongoing",
                "frequency": "1x per week or HEP",
                "focus": ["Independent management", "Prevention", "Wellness"]
            }
        }
    
    def _generate_patient_summary(self, report: Dict[str, Any]) -> str:
        """Generate patient-friendly summary"""
        summary = (
            "Thank you for completing the assessment. Based on your responses, "
            f"I've identified your main concern as related to {report['analysis']['chief_complaint'][:100]}. "
            f"Your risk level has been assessed as {report['risk_assessment'].split('-')[0].strip()}. "
            "I've prepared a comprehensive report for your physical therapist with treatment recommendations. "
            "They will review this and develop a personalized treatment plan for you. "
            "Is there anything else you'd like me to note before we conclude?"
        )
        return summary
    
    async def process_message(self, message: Dict[str, Any]) -> Dict[str, Any]:
        """Process incoming messages"""
        msg_type = message.get("type")
        
        if msg_type == "start_assessment":
            self.current_question_index = 0
            self.responses = []
            self.assessment_complete = False
            await self.ask_current_question()
            return {"status": "assessment_started"}
        
        elif msg_type == "skip_question":
            self.current_question_index += 1
            await self.ask_current_question()
            return {"status": "question_skipped"}
        
        elif msg_type == "get_progress":
            return {
                "current_question": self.current_question_index + 1,
                "total_questions": len(self.ASSESSMENT_FLOW),
                "percentage": (self.current_question_index / len(self.ASSESSMENT_FLOW)) * 100
            }
        
        elif msg_type == "get_report":
            if self.assessment_complete:
                return {"report": self._generate_report()}
            else:
                return {"error": "Assessment not complete"}
        
        return {"status": "unknown_message_type"}
    
    async def on_cleanup(self):
        """Clean up resources"""
        if self.voice_assistant:
            await self.voice_assistant.aclose()
        
        self.logger.info("pt_assessment_cleanup_complete")