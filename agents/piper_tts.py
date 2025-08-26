#!/usr/bin/env python3
"""
Piper TTS plugin for LiveKit
Ultra-fast local TTS for real-time conversation
Based on KittenML TTS implementation pattern
"""

import asyncio
import aiohttp
import numpy as np
import logging
from dataclasses import dataclass
from typing import Optional
import struct

from livekit import rtc
from livekit.agents import (
    tts,
    utils,
    APIConnectionError,
    APIConnectOptions,
    DEFAULT_API_CONNECT_OPTIONS,
)

logger = logging.getLogger(__name__)

# Audio constants for Piper
PIPER_SAMPLE_RATE = 22050  # Piper default sample rate
PIPER_CHANNELS = 1


@dataclass
class _TTSOptions:
    """Internal dataclass to store TTS options"""
    voice: str
    speaker_id: int
    length_scale: float  # Speed control
    noise_scale: float
    noise_w: float


class TTS(tts.TTS):
    """
    Piper TTS implementation for LiveKit
    
    This implementation uses HTTP API for simplicity and reliability,
    following the KittenML pattern that has proven to work well.
    """
    
    def __init__(
        self,
        *,
        voice: str = "en_US-amy-medium",
        speaker_id: int = 0,
        length_scale: float = 1.0,  # 0.75 = faster, 1.25 = slower
        noise_scale: float = 0.667,
        noise_w: float = 0.333,
        base_url: str = "http://localhost:5000",
    ) -> None:
        """
        Initialize Piper TTS
        
        Args:
            voice: Piper voice model to use
            speaker_id: Speaker ID for multi-speaker models
            length_scale: Speed control (1.0 = normal)
            noise_scale: Variation in speech
            noise_w: Phoneme duration variation
            base_url: URL of Piper HTTP server
        """
        # Initialize parent with required parameters (matching OpenAI TTS pattern)
        super().__init__(
            capabilities=tts.TTSCapabilities(streaming=False),
            sample_rate=PIPER_SAMPLE_RATE,
            num_channels=PIPER_CHANNELS,
        )
        
        self._opts = _TTSOptions(
            voice=voice,
            speaker_id=speaker_id,
            length_scale=length_scale,
            noise_scale=noise_scale,
            noise_w=noise_w,
        )
        
        self._base_url = base_url.rstrip('/')
        
        logger.info(f"Initialized Piper TTS: voice={voice}, url={base_url}")
    
    def synthesize(
        self,
        text: str,
        *,
        conn_options: APIConnectOptions = DEFAULT_API_CONNECT_OPTIONS,
    ) -> "ChunkedStream":
        """Create a stream for synthesizing text"""
        return ChunkedStream(
            tts=self,
            input_text=text,
            conn_options=conn_options,
        )
    
    @property
    def name(self):
        return f"PiperTTS-{self._opts.voice}"


class ChunkedStream(tts.ChunkedStream):
    """
    Chunked stream implementation for Piper TTS
    Following the KittenML pattern for reliable audio generation
    """
    
    def __init__(
        self,
        *,
        tts: TTS,
        input_text: str,
        conn_options: APIConnectOptions,
    ) -> None:
        super().__init__(tts=tts, input_text=input_text, conn_options=conn_options)
        self._tts: TTS = tts
        self._audio_generated = False
    
    async def _run(self, output_emitter: tts.AudioEmitter):
        """
        Generate audio using Piper TTS and emit it through the output emitter.
        This is the core method that must be implemented.
        """
        if self._audio_generated:
            return
        
        # Validate input
        if not self.input_text or not self.input_text.strip():
            logger.warning("Empty text provided to Piper TTS, skipping")
            return
        
        request_id = utils.shortuuid()
        
        try:
            # Clean the text: only remove emotion markers  
            import re
            
            clean_text = self.input_text.strip()
            
            # Remove emotion markers like *smiles*, *laughs*, etc.
            clean_text = re.sub(r'\*[^*]+\*', '', clean_text)
            
            # Remove multiple spaces
            clean_text = re.sub(r'\s+', ' ', clean_text).strip()
            
            # Add padding to avoid cut-offs
            padded_text = clean_text + " ... "
            
            logger.debug(f"Original text: {self.input_text[:100]}...")
            logger.debug(f"Cleaned text: {clean_text[:100]}...")
            
            # Get audio from Piper
            audio_bytes = await self._fetch_audio(padded_text)
            
            if not audio_bytes:
                logger.warning("No audio data received from Piper")
                return
            
            # Initialize the output emitter with PCM format
            output_emitter.initialize(
                request_id=request_id,
                sample_rate=PIPER_SAMPLE_RATE,
                num_channels=PIPER_CHANNELS,
                mime_type="audio/pcm",  # PCM format for raw audio
            )
            
            # Push all audio data at once (Piper doesn't stream)
            output_emitter.push(audio_bytes)
            
            # Flush the emitter to indicate completion
            output_emitter.flush()
            
            self._audio_generated = True
            logger.debug(f"Successfully synthesized audio: request_id={request_id}")
            
        except Exception as e:
            logger.error(f"Piper TTS synthesis failed: {e}")
            raise RuntimeError(f"Piper TTS synthesis failed: {str(e)}")
        finally:
            # Ensure the emitter is properly closed
            try:
                output_emitter.end_input()
            except:
                pass
    
    async def _fetch_audio(self, text: str) -> bytes:
        """
        Fetch audio from Piper HTTP API
        
        Returns raw PCM audio bytes
        """
        timeout = aiohttp.ClientTimeout(total=10.0)
        
        async with aiohttp.ClientSession(timeout=timeout) as session:
            # Piper's HTTP API endpoint
            url = f"{self._tts._base_url}/api/text-to-speech"
            
            logger.debug(f"Requesting TTS from {url} with text: {text[:50]}...")
            
            # Send as plain text, NOT JSON - this prevents Piper from saying "text:"
            async with session.post(
                url, 
                data=text.strip(),  # Plain text, not JSON!
                headers={"Content-Type": "text/plain"}
            ) as response:
                if response.status != 200:
                    error_text = await response.text()
                    raise APIConnectionError(
                        f"Piper returned status {response.status}: {error_text}"
                    )
                
                # Read all audio data
                audio_data = await response.read()
                logger.debug(f"Received {len(audio_data)} bytes of audio")
                
                # Piper returns WAV format, extract PCM data
                import wave
                import io
                
                # Parse WAV file
                wav_buffer = io.BytesIO(audio_data)
                with wave.open(wav_buffer, 'rb') as wav_file:
                    # Read audio frames as PCM
                    pcm_data = wav_file.readframes(wav_file.getnframes())
                    
                return pcm_data


# Alternative Wyoming Protocol implementation for true streaming
# This is more complex but provides lower latency
class WyomingTTS(tts.TTS):
    """
    Wyoming Protocol implementation for Piper TTS
    Provides true streaming with lower latency
    """
    
    def __init__(
        self,
        *,
        voice: str = "en_US-amy-medium",
        host: str = "localhost",
        port: int = 10200,
    ) -> None:
        super().__init__(
            capabilities=tts.TTSCapabilities(streaming=True),
            sample_rate=PIPER_SAMPLE_RATE,
            num_channels=PIPER_CHANNELS,
        )
        
        self._voice = voice
        self._host = host
        self._port = port
        
        logger.info(f"Initialized Wyoming Piper TTS: voice={voice}, {host}:{port}")
    
    def synthesize(
        self,
        text: str,
        *,
        conn_options: APIConnectOptions = DEFAULT_API_CONNECT_OPTIONS,
    ) -> "WyomingStream":
        """Create a streaming instance"""
        return WyomingStream(
            tts=self,
            input_text=text,
            conn_options=conn_options,
        )


class WyomingStream(tts.ChunkedStream):
    """Wyoming protocol streaming implementation"""
    
    def __init__(
        self,
        *,
        tts: WyomingTTS,
        input_text: str,
        conn_options: APIConnectOptions,
    ) -> None:
        super().__init__(tts=tts, input_text=input_text, conn_options=conn_options)
        self._tts: WyomingTTS = tts
    
    async def _run(self, output_emitter: tts.AudioEmitter):
        """Stream audio via Wyoming protocol"""
        
        if not self.input_text or not self.input_text.strip():
            return
        
        request_id = utils.shortuuid()
        
        try:
            # Connect to Wyoming server
            reader, writer = await asyncio.open_connection(
                self._tts._host, 
                self._tts._port
            )
            
            # Initialize emitter
            output_emitter.initialize(
                request_id=request_id,
                sample_rate=self._tts.sample_rate,
                num_channels=self._tts.num_channels,
                mime_type="audio/pcm",
                stream=True,  # Enable streaming mode
            )
            
            # Send Wyoming protocol request
            # Format: JSON command followed by newline
            import json
            command = {
                "type": "synthesize",
                "data": {
                    "text": self.input_text.strip(),
                    "voice": self._tts._voice,
                }
            }
            
            writer.write(json.dumps(command).encode() + b'\n')
            await writer.drain()
            
            # Read streaming audio response
            while True:
                # Wyoming sends chunks with 4-byte length prefix
                try:
                    length_bytes = await reader.readexactly(4)
                    chunk_length = struct.unpack('>I', length_bytes)[0]
                    
                    if chunk_length == 0:
                        break
                    
                    audio_chunk = await reader.readexactly(chunk_length)
                    
                    # Push audio chunk directly
                    output_emitter.push(audio_chunk)
                    
                except asyncio.IncompleteReadError:
                    break
            
            # Close connection
            writer.close()
            await writer.wait_closed()
            
            # Flush and close emitter
            output_emitter.flush()
            
        except Exception as e:
            logger.error(f"Wyoming TTS error: {e}")
            raise APIConnectionError(f"Wyoming TTS error: {str(e)}")
        finally:
            try:
                output_emitter.end_input()
            except:
                pass