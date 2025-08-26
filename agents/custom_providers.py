#!/usr/bin/env python3
"""
Custom STT and TTS providers for LiveKit agents
Implements Vosk STT and Orpheus TTS as LiveKit-compatible providers
"""

import asyncio
import json
import logging
import os
import zipfile
import urllib.request
from typing import Optional, AsyncIterator
from dataclasses import dataclass

import aiohttp
import numpy as np
import vosk

from livekit import rtc
from livekit.agents import stt, tts, utils
from livekit.agents.utils import APIConnectOptions

logger = logging.getLogger(__name__)


# ============================================================================
# Vosk STT Provider - Completely Offline Speech Recognition
# ============================================================================

class VoskSTT(stt.STT):
    """Vosk STT provider for completely offline speech recognition"""
    
    def __init__(self, model_path: Optional[str] = None, sample_rate: int = 16000):
        """
        Initialize Vosk STT
        model_path: Path to Vosk model directory (will download if not provided)
        sample_rate: Audio sample rate (16000 recommended)
        """
        super().__init__(
            capabilities=stt.STTCapabilities(
                streaming=True,
                interim_results=True
            )
        )
        
        self._sample_rate = sample_rate
        
        # Download model if not provided
        if model_path is None:
            model_path = self._download_model()
        
        # Initialize Vosk model
        logger.info(f"Loading Vosk model from {model_path}")
        self._model = vosk.Model(model_path)
        logger.info("Vosk model loaded successfully")
    
    def _download_model(self) -> str:
        """Download a lightweight Vosk model if not present"""
        models_dir = os.path.expanduser("~/.cache/vosk-models")
        os.makedirs(models_dir, exist_ok=True)
        
        # Use small English model (40MB) for fast downloads
        model_name = "vosk-model-small-en-us-0.15"
        model_path = os.path.join(models_dir, model_name)
        
        if os.path.exists(model_path):
            logger.info(f"Using existing Vosk model: {model_path}")
            return model_path
        
        # Download the model
        model_url = f"https://alphacephei.com/vosk/models/{model_name}.zip"
        zip_path = os.path.join(models_dir, f"{model_name}.zip")
        
        logger.info(f"Downloading Vosk model from {model_url}")
        logger.info("This is a one-time download (~40MB)")
        
        try:
            urllib.request.urlretrieve(model_url, zip_path)
            
            # Extract the model
            logger.info("Extracting model...")
            with zipfile.ZipFile(zip_path, 'r') as zip_ref:
                zip_ref.extractall(models_dir)
            
            # Clean up zip file
            os.remove(zip_path)
            
            logger.info(f"Vosk model downloaded and extracted to {model_path}")
            return model_path
            
        except Exception as e:
            logger.error(f"Failed to download Vosk model: {e}")
            raise
    
    async def _recognize_impl(
        self,
        buffer: utils.AudioBuffer,
        *,
        language: str | None,
        conn_options: APIConnectOptions,
    ) -> stt.SpeechEvent:
        """Recognize speech from audio buffer using Vosk"""
        try:
            # Create recognizer for this recognition
            rec = vosk.KaldiRecognizer(self._model, self._sample_rate)
            
            # Combine audio frames into single buffer
            combined_frame = rtc.combine_audio_frames(buffer)
            
            # Convert to 16-bit PCM at correct sample rate
            audio_data = combined_frame.remix_and_resample(
                sample_rate=self._sample_rate,
                num_channels=1
            )
            
            # Convert to bytes for Vosk
            audio_bytes = audio_data.data.tobytes()
            
            # Run recognition in executor to avoid blocking
            loop = asyncio.get_event_loop()
            
            def recognize():
                rec.AcceptWaveform(audio_bytes)
                result = json.loads(rec.FinalResult())
                return result.get('text', '')
            
            text = await loop.run_in_executor(None, recognize)
            
            return stt.SpeechEvent(
                type=stt.SpeechEventType.FINAL_TRANSCRIPT,
                alternatives=[
                    stt.SpeechData(
                        text=text,
                        language=language or "en",
                        confidence=1.0
                    )
                ]
            )
            
        except Exception as e:
            logger.error(f"Vosk recognition error: {e}")
            return stt.SpeechEvent(
                type=stt.SpeechEventType.FINAL_TRANSCRIPT,
                alternatives=[
                    stt.SpeechData(
                        text="",
                        language=language or "en",
                        confidence=0.0
                    )
                ]
            )
    
    def stream(
        self,
        *,
        language: str | None = None,
        conn_options: APIConnectOptions = APIConnectOptions(),
    ) -> "VoskSpeechStream":
        """Create a streaming recognition session"""
        return VoskSpeechStream(
            stt=self,
            conn_options=conn_options,
            model=self._model,
            sample_rate=self._sample_rate,
            language=language or "en"
        )


class VoskSpeechStream(stt.SpeechStream):
    """Streaming recognition session for Vosk"""
    
    def __init__(
        self,
        *,
        stt: VoskSTT,
        conn_options: APIConnectOptions,
        model: vosk.Model,
        sample_rate: int,
        language: str
    ):
        super().__init__(stt=stt, conn_options=conn_options)
        self._recognizer = vosk.KaldiRecognizer(model, sample_rate)
        self._language = language
        self._sample_rate = sample_rate
        self._queue = asyncio.Queue()
        self._task = None
    
    async def _run(self) -> None:
        """Internal run method for processing"""
        # This method is called by the base class
        pass
    
    def push_frame(self, frame: rtc.AudioFrame) -> None:
        """Process audio frame for streaming recognition"""
        try:
            # Resample if needed
            if frame.sample_rate != self._sample_rate:
                frame = frame.remix_and_resample(
                    sample_rate=self._sample_rate,
                    num_channels=1
                )
            
            # Convert to bytes
            audio_bytes = frame.data.tobytes()
            
            # Process with Vosk
            if self._recognizer.AcceptWaveform(audio_bytes):
                # Final result for this segment
                result = json.loads(self._recognizer.Result())
                text = result.get('text', '')
                if text:
                    event = stt.SpeechEvent(
                        type=stt.SpeechEventType.FINAL_TRANSCRIPT,
                        alternatives=[
                            stt.SpeechData(
                                text=text,
                                language=self._language,
                                confidence=1.0
                            )
                        ]
                    )
                    self._event_ch.send_nowait(event)
            else:
                # Partial result
                partial = json.loads(self._recognizer.PartialResult())
                text = partial.get('partial', '')
                if text:
                    event = stt.SpeechEvent(
                        type=stt.SpeechEventType.INTERIM_TRANSCRIPT,
                        alternatives=[
                            stt.SpeechData(
                                text=text,
                                language=self._language,
                                confidence=0.5
                            )
                        ]
                    )
                    self._event_ch.send_nowait(event)
        except Exception as e:
            logger.error(f"Error in streaming recognition: {e}")
    
    async def aclose(self) -> None:
        """Close the streaming session"""
        # Get any final results
        result = json.loads(self._recognizer.FinalResult())
        text = result.get('text', '')
        if text:
            event = stt.SpeechEvent(
                type=stt.SpeechEventType.FINAL_TRANSCRIPT,
                alternatives=[
                    stt.SpeechData(
                        text=text,
                        language=self._language,
                        confidence=1.0
                    )
                ]
            )
            self._event_ch.send_nowait(event)
        await super().aclose()


# ============================================================================
# Orpheus TTS Provider - High-Quality Local TTS
# ============================================================================

@dataclass
class OrpheusTTSOptions:
    """Options for Orpheus TTS"""
    model: str = "orpheus"
    voice: str = "tara"
    temperature: float = 0.7
    speed: float = 1.0


class OrpheusTTS(tts.TTS):
    """Orpheus TTS provider for high-quality local text-to-speech"""
    
    def __init__(
        self,
        *,
        base_url: str = "http://localhost:5005/v1",
        api_key: str = "not-needed",
        voice: str = "tara",
        model: str = "orpheus",
        sample_rate: int = 24000,
    ):
        """
        Initialize Orpheus TTS
        base_url: URL of Orpheus TTS server
        api_key: API key (not needed for local)
        voice: Voice to use (e.g., "tara")
        model: Model name
        sample_rate: Audio sample rate
        """
        super().__init__(
            capabilities=tts.TTSCapabilities(
                streaming=True,
            )
        )
        
        self._base_url = base_url.rstrip('/')
        self._api_key = api_key
        self._voice = voice
        self._model = model
        self._sample_rate = sample_rate
        self._session = None
        
        logger.info(f"Initialized Orpheus TTS with voice: {voice}")
    
    async def _ensure_session(self):
        """Ensure aiohttp session exists"""
        if self._session is None:
            self._session = aiohttp.ClientSession()
    
    async def synthesize(
        self,
        text: str,
        *,
        conn_options: APIConnectOptions = APIConnectOptions(),
    ) -> tts.ChunkedStream:
        """Synthesize speech from text"""
        await self._ensure_session()
        
        try:
            # Prepare request to Orpheus TTS
            headers = {
                "Authorization": f"Bearer {self._api_key}",
                "Content-Type": "application/json"
            }
            
            data = {
                "model": self._model,
                "input": text,
                "voice": self._voice,
                "response_format": "pcm",  # Raw PCM audio
                "speed": 1.0
            }
            
            url = f"{self._base_url}/audio/speech"
            
            # Make request
            async with self._session.post(url, json=data, headers=headers) as response:
                if response.status != 200:
                    error_text = await response.text()
                    logger.error(f"Orpheus TTS error: {error_text}")
                    raise Exception(f"TTS request failed: {error_text}")
                
                # Read audio data
                audio_data = await response.read()
                
                # Convert to numpy array (assuming 16-bit PCM)
                audio_array = np.frombuffer(audio_data, dtype=np.int16)
                
                # Create audio frame
                frame = rtc.AudioFrame(
                    data=audio_array,
                    sample_rate=self._sample_rate,
                    num_channels=1,
                    samples_per_channel=len(audio_array)
                )
                
                # Return as chunked stream
                return OrpheusChunkedStream([frame])
                
        except Exception as e:
            logger.error(f"Orpheus TTS synthesis error: {e}")
            raise
    
    def stream(
        self,
        *,
        conn_options: APIConnectOptions = APIConnectOptions(),
    ) -> "OrpheusSynthesizeStream":
        """Create a streaming synthesis session"""
        return OrpheusSynthesizeStream(
            tts=self,
            conn_options=conn_options,
            base_url=self._base_url,
            api_key=self._api_key,
            voice=self._voice,
            model=self._model,
            sample_rate=self._sample_rate
        )
    
    async def aclose(self) -> None:
        """Close the TTS provider"""
        if self._session:
            await self._session.close()
            self._session = None


class OrpheusChunkedStream(tts.ChunkedStream):
    """Chunked stream for Orpheus TTS output"""
    
    def __init__(self, frames: list[rtc.AudioFrame]):
        self._frames = frames
        self._index = 0
    
    async def __anext__(self) -> tts.SynthesizedAudio:
        if self._index >= len(self._frames):
            raise StopAsyncIteration
        
        frame = self._frames[self._index]
        self._index += 1
        
        return tts.SynthesizedAudio(
            text="",  # We don't track text segments in this simple implementation
            audio=frame
        )
    
    async def aclose(self) -> None:
        """Close the stream"""
        pass


class OrpheusSynthesizeStream(tts.SynthesizeStream):
    """Streaming synthesis for Orpheus TTS"""
    
    def __init__(
        self,
        *,
        tts: OrpheusTTS,
        conn_options: APIConnectOptions,
        base_url: str,
        api_key: str,
        voice: str,
        model: str,
        sample_rate: int
    ):
        super().__init__(tts=tts, conn_options=conn_options)
        self._base_url = base_url
        self._api_key = api_key
        self._voice = voice
        self._model = model
        self._sample_rate = sample_rate
        self._session = None
        self._text_queue = asyncio.Queue()
        self._audio_queue = asyncio.Queue()
        self._task = None
    
    async def _ensure_session(self):
        """Ensure aiohttp session exists"""
        if self._session is None:
            self._session = aiohttp.ClientSession()
    
    async def _run(self) -> None:
        """Internal run method for processing text"""
        await self._ensure_session()
        
        try:
            while True:
                try:
                    text = await asyncio.wait_for(self._text_queue.get(), timeout=0.1)
                    
                    if text is None:  # End of input
                        break
                    
                    # Synthesize the text
                    headers = {
                        "Authorization": f"Bearer {self._api_key}",
                        "Content-Type": "application/json"
                    }
                    
                    data = {
                        "model": self._model,
                        "input": text,
                        "voice": self._voice,
                        "response_format": "pcm",
                        "speed": 1.0
                    }
                    
                    url = f"{self._base_url}/audio/speech"
                    
                    async with self._session.post(url, json=data, headers=headers) as response:
                        if response.status == 200:
                            audio_data = await response.read()
                            audio_array = np.frombuffer(audio_data, dtype=np.int16)
                            
                            frame = rtc.AudioFrame(
                                data=audio_array,
                                sample_rate=self._sample_rate,
                                num_channels=1,
                                samples_per_channel=len(audio_array)
                            )
                            
                            # Send synthesized audio
                            audio = tts.SynthesizedAudio(text=text, audio=frame)
                            self._event_ch.send_nowait(audio)
                            
                except asyncio.TimeoutError:
                    continue
                    
        except Exception as e:
            logger.error(f"Orpheus streaming synthesis error: {e}")
        finally:
            if self._session:
                await self._session.close()
                self._session = None
    
    def push_text(self, text: str) -> None:
        """Add text to synthesis queue"""
        self._text_queue.put_nowait(text)
    
    def flush(self) -> None:
        """Flush any pending synthesis"""
        # In this simple implementation, we process text immediately
        pass
    
    async def aclose(self) -> None:
        """Close the stream"""
        self._text_queue.put_nowait(None)  # Signal end of input
        if self._task:
            await self._task
        if self._session:
            await self._session.close()
            self._session = None
        await super().aclose()