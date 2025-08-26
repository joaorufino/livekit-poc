#!/usr/bin/env python3
"""
Local STT and TTS providers for running completely offline
"""

import asyncio
import tempfile
import subprocess
import logging
from typing import Optional
import whisper
import numpy as np
from livekit.agents import stt, tts
from livekit import rtc

logger = logging.getLogger(__name__)

class LocalWhisperSTT(stt.STT):
    """Local Whisper STT using openai-whisper package"""
    
    def __init__(self, model_size: str = "base"):
        """
        Initialize local Whisper model
        model_size: tiny, base, small, medium, large
        """
        super().__init__()
        logger.info(f"Loading Whisper model: {model_size}")
        self._model = whisper.load_model(model_size)
        logger.info(f"Whisper model loaded: {model_size}")
    
    async def _recognize_impl(
        self,
        buffer: rtc.AudioFrame,
        *,
        language: Optional[str] = None,
        conn_options: Optional[object] = None,
    ) -> stt.SpeechEvent:
        """Recognize speech from audio buffer using local Whisper"""
        try:
            # Convert AudioFrame to numpy array
            audio_data = np.frombuffer(buffer.data, dtype=np.int16).astype(np.float32) / 32768.0
            
            # Run Whisper transcription in executor to avoid blocking
            loop = asyncio.get_event_loop()
            result = await loop.run_in_executor(
                None, 
                self._model.transcribe,
                audio_data,
                {"language": language or "en"}
            )
            
            text = result["text"].strip()
            
            return stt.SpeechEvent(
                type=stt.SpeechEventType.FINAL_TRANSCRIPT,
                alternatives=[stt.SpeechData(text=text, confidence=1.0)]
            )
        except Exception as e:
            logger.error(f"Whisper transcription error: {e}")
            return stt.SpeechEvent(
                type=stt.SpeechEventType.FINAL_TRANSCRIPT,
                alternatives=[stt.SpeechData(text="", confidence=0.0)]
            )


class LocalEspeakTTS(tts.TTS):
    """Local TTS using espeak (available on most Linux systems)"""
    
    def __init__(self, voice: str = "en", speed: int = 150):
        """
        Initialize espeak TTS
        voice: language/voice to use
        speed: speaking rate (words per minute)
        """
        super().__init__()
        self._voice = voice
        self._speed = speed
        
        # Check if espeak is available
        try:
            subprocess.run(["espeak", "--version"], capture_output=True, check=True)
            logger.info("espeak TTS initialized")
        except Exception as e:
            logger.error(f"espeak not found. Install with: sudo apt-get install espeak")
            raise
    
    async def synthesize(
        self,
        text: str,
        *,
        conn_options: Optional[object] = None,
    ) -> "tts.ChunkedStream":
        """Synthesize speech from text using espeak"""
        # Create a simple chunked stream
        return LocalEspeakChunkedStream(text, self._voice, self._speed)


class LocalEspeakChunkedStream(tts.ChunkedStream):
    """Chunked stream for espeak TTS output"""
    
    def __init__(self, text: str, voice: str, speed: int):
        super().__init__()
        self._text = text
        self._voice = voice
        self._speed = speed
        self._synthesized = False
    
    async def _run(self):
        """Generate audio using espeak"""
        if self._synthesized:
            return
            
        try:
            # Use a temporary file for the audio output
            with tempfile.NamedTemporaryFile(suffix=".wav", delete=False) as tmp_file:
                tmp_path = tmp_file.name
            
            # Run espeak to generate audio
            cmd = [
                "espeak",
                "-v", self._voice,
                "-s", str(self._speed),
                "-w", tmp_path,
                self._text
            ]
            
            process = await asyncio.create_subprocess_exec(
                *cmd,
                stdout=asyncio.subprocess.PIPE,
                stderr=asyncio.subprocess.PIPE
            )
            await process.communicate()
            
            # Read the generated audio file
            with open(tmp_path, "rb") as f:
                audio_data = f.read()
            
            # Create audio frame from the data
            # Note: This is simplified - proper implementation would parse WAV format
            frame = rtc.AudioFrame(
                data=audio_data,
                sample_rate=22050,  # espeak default
                num_channels=1,
                samples_per_channel=len(audio_data) // 2  # 16-bit audio
            )
            
            # Send the audio frame
            self._event_ch.send_nowait(
                tts.SynthesizedAudio(
                    text=self._text,
                    data=frame
                )
            )
            
            self._synthesized = True
            
        except Exception as e:
            logger.error(f"espeak synthesis error: {e}")
        finally:
            # Clean up temp file
            try:
                import os
                os.unlink(tmp_path)
            except:
                pass


# Alternative: Use pyttsx3 for cross-platform TTS
try:
    import pyttsx3
    
    class LocalPyttsx3TTS(tts.TTS):
        """Local TTS using pyttsx3 (cross-platform)"""
        
        def __init__(self):
            super().__init__()
            self._engine = pyttsx3.init()
            self._engine.setProperty('rate', 150)
            logger.info("pyttsx3 TTS initialized")
        
        async def synthesize(
            self,
            text: str,
            *,
            conn_options: Optional[object] = None,
        ) -> "tts.ChunkedStream":
            """Synthesize speech from text using pyttsx3"""
            return LocalPyttsx3ChunkedStream(text, self._engine)
    
    
    class LocalPyttsx3ChunkedStream(tts.ChunkedStream):
        """Chunked stream for pyttsx3 TTS output"""
        
        def __init__(self, text: str, engine):
            super().__init__()
            self._text = text
            self._engine = engine
            self._synthesized = False
        
        async def _run(self):
            """Generate audio using pyttsx3"""
            if self._synthesized:
                return
                
            try:
                # Use a temporary file for the audio output
                with tempfile.NamedTemporaryFile(suffix=".wav", delete=False) as tmp_file:
                    tmp_path = tmp_file.name
                
                # Save audio to file
                loop = asyncio.get_event_loop()
                await loop.run_in_executor(
                    None,
                    self._engine.save_to_file,
                    self._text,
                    tmp_path
                )
                await loop.run_in_executor(None, self._engine.runAndWait)
                
                # Read the generated audio file
                with open(tmp_path, "rb") as f:
                    audio_data = f.read()
                
                # Create audio frame from the data
                frame = rtc.AudioFrame(
                    data=audio_data,
                    sample_rate=22050,
                    num_channels=1,
                    samples_per_channel=len(audio_data) // 2
                )
                
                # Send the audio frame
                self._event_ch.send_nowait(
                    tts.SynthesizedAudio(
                        text=self._text,
                        data=frame
                    )
                )
                
                self._synthesized = True
                
            except Exception as e:
                logger.error(f"pyttsx3 synthesis error: {e}")
            finally:
                # Clean up temp file
                try:
                    import os
                    os.unlink(tmp_path)
                except:
                    pass

except ImportError:
    logger.warning("pyttsx3 not available")
    LocalPyttsx3TTS = None