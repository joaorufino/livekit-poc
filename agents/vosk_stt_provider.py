#!/usr/bin/env python3
"""
Vosk STT provider for LiveKit agents
Completely offline speech-to-text using Vosk
"""

import asyncio
import json
import logging
import os
import zipfile
import urllib.request
from typing import Optional
from livekit.agents import stt
from livekit.agents.utils import AudioBuffer
from livekit import rtc
import vosk
import numpy as np

logger = logging.getLogger(__name__)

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
                streaming=False,
                interim_results=False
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
            # Download with progress
            def download_progress(block_num, block_size, total_size):
                downloaded = block_num * block_size
                percent = min(downloaded * 100 / total_size, 100)
                if block_num % 100 == 0:  # Update every 100 blocks
                    logger.info(f"Download progress: {percent:.1f}%")
            
            urllib.request.urlretrieve(model_url, zip_path, reporthook=download_progress)
            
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
            logger.info("You can manually download from https://alphacephei.com/vosk/models")
            raise
    
    async def _recognize_impl(
        self,
        buffer: AudioBuffer,
        *,
        language: str | None,
        conn_options: object,
    ) -> stt.SpeechEvent:
        """Recognize speech from audio buffer using Vosk"""
        try:
            # Create recognizer for this recognition
            rec = vosk.KaldiRecognizer(self._model, self._sample_rate)
            
            # Combine audio frames into single buffer
            combined_frame = rtc.combine_audio_frames(buffer)
            
            # Convert to 16-bit PCM at correct sample rate
            # Use resampler if needed
            if combined_frame.sample_rate != self._sample_rate or combined_frame.num_channels != 1:
                resampler = rtc.AudioResampler(
                    quality=rtc.AudioResamplerQuality.MEDIUM,
                    input_rate=combined_frame.sample_rate,
                    output_rate=self._sample_rate,
                    num_channels=1
                )
                resampled_frames = resampler.push(combined_frame)
                resampled_frames.extend(resampler.flush())
                if resampled_frames:
                    audio_data = rtc.combine_audio_frames(resampled_frames)
                else:
                    audio_data = combined_frame
            else:
                audio_data = combined_frame
            
            # Convert to bytes for Vosk
            audio_bytes = audio_data.data.tobytes()
            
            # Run recognition in executor to avoid blocking
            loop = asyncio.get_event_loop()
            
            def recognize():
                # Process audio
                rec.AcceptWaveform(audio_bytes)
                # Get final result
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


class VoskStreamingSTT(stt.STT):
    """Vosk STT with streaming support for real-time transcription"""
    
    def __init__(self, model_path: Optional[str] = None, sample_rate: int = 16000):
        """Initialize streaming Vosk STT"""
        super().__init__(
            capabilities=stt.STTCapabilities(
                streaming=True,
                interim_results=True
            )
        )
        
        self._sample_rate = sample_rate
        
        # Download model if not provided
        if model_path is None:
            model_path = VoskSTT._download_model(self)
        
        # Initialize Vosk model
        logger.info(f"Loading Vosk model for streaming from {model_path}")
        self._model = vosk.Model(model_path)
        logger.info("Vosk streaming model loaded successfully")
    
    def stream(
        self,
        *,
        language: str | None = None,
        conn_options: object = None,
    ) -> "VoskSTTStream":
        """Create a streaming recognition session"""
        return VoskSTTStream(
            stt_instance=self,
            model=self._model,
            sample_rate=self._sample_rate,
            language=language or "en"
        )


class VoskSTTStream(stt.SpeechStream):
    """Streaming recognition session for Vosk"""
    
    def __init__(self, stt_instance, model: vosk.Model, sample_rate: int, language: str):
        # SpeechStream requires the STT instance and connection options
        from livekit.agents.utils import APIConnectOptions
        super().__init__(stt=stt_instance, conn_options=APIConnectOptions())
        self._recognizer = vosk.KaldiRecognizer(model, sample_rate)
        self._language = language
        self._sample_rate = sample_rate
    
    def push_frame(self, frame: rtc.AudioFrame) -> None:
        """Process audio frame for streaming recognition"""
        try:
            # Resample if needed
            if frame.sample_rate != self._sample_rate or frame.num_channels != 1:
                resampler = rtc.AudioResampler(
                    quality=rtc.AudioResamplerQuality.MEDIUM,
                    input_rate=frame.sample_rate,
                    output_rate=self._sample_rate,
                    num_channels=1
                )
                resampled_frames = resampler.push(frame)
                resampled_frames.extend(resampler.flush())
                if resampled_frames:
                    frame = rtc.combine_audio_frames(resampled_frames)
                # If no frames returned, keep original frame
                # (this shouldn't happen but handle it gracefully)
            
            # Convert to bytes
            audio_bytes = frame.data.tobytes()
            
            # Process with Vosk
            if self._recognizer.AcceptWaveform(audio_bytes):
                # Final result for this segment
                result = json.loads(self._recognizer.Result())
                text = result.get('text', '')
                if text:
                    self._queue.put_nowait(
                        stt.SpeechEvent(
                            type=stt.SpeechEventType.FINAL_TRANSCRIPT,
                            alternatives=[
                                stt.SpeechData(
                                    text=text,
                                    language=self._language,
                                    confidence=1.0
                                )
                            ]
                        )
                    )
            else:
                # Partial result
                partial = json.loads(self._recognizer.PartialResult())
                text = partial.get('partial', '')
                if text:
                    self._queue.put_nowait(
                        stt.SpeechEvent(
                            type=stt.SpeechEventType.INTERIM_TRANSCRIPT,
                            alternatives=[
                                stt.SpeechData(
                                    text=text,
                                    language=self._language,
                                    confidence=0.5
                                )
                            ]
                        )
                    )
        except Exception as e:
            logger.error(f"Error in streaming recognition: {e}")
    
    async def aclose(self) -> None:
        """Close the streaming session"""
        # Get any final results
        result = json.loads(self._recognizer.FinalResult())
        text = result.get('text', '')
        if text:
            self._queue.put_nowait(
                stt.SpeechEvent(
                    type=stt.SpeechEventType.FINAL_TRANSCRIPT,
                    alternatives=[
                        stt.SpeechData(
                            text=text,
                            language=self._language,
                            confidence=1.0
                        )
                    ]
                )
            )
        await super().aclose()