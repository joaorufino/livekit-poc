# LiveKit Agents - Clean Architecture

This directory contains LiveKit agents with a clean, maintainable architecture that eliminates code duplication.

## Architecture Overview

- **`base_agent.py`** - Base class containing all common functionality
- **`pt_assessment_agent_clean.py`** - PT Assessment Agent (inherits from BaseAgent)
- **`person_agent_clean.py`** - Person/Patient Agent (inherits from BaseAgent)
- **`prompts.py`** - Unified prompts for all agents
- **`start_pt_assessment.sh`** - Startup script for PT Assessment Agent
- **`start_person_agent.sh`** - Startup script for Person Agent

## Key Benefits

✅ **No Code Duplication** - Common functionality is in the base class  
✅ **Easy Maintenance** - Changes to common logic only need to be made in one place  
✅ **Clean Separation** - Each agent focuses only on its specific behavior  
✅ **Consistent Interface** - All agents follow the same pattern  
✅ **Easy to Extend** - Adding new agents is straightforward  

## How It Works

1. **BaseAgent** provides common functionality:
   - Session management
   - STT/TTS configuration
   - Event handling setup
   - Data message publishing
   - Room connection and setup

2. **Specific Agents** inherit from BaseAgent and implement:
   - Agent-specific prompts and instructions
   - Custom event handling logic
   - Agent-specific data processing

3. **Factory Pattern** creates agents with proper configuration

## Usage

### Starting PT Assessment Agent
```bash
# From repository root
./start_pt_assessment.sh
```

### Starting Person Agent
```bash
# From repository root
./start_person_agent.sh
```

### Manual Start
```bash
# From repository root
cd agents
source venv/bin/activate
python pt_assessment_agent_clean.py  # Port 8081
python person_agent_clean.py         # Port 8082
```

## Configuration

Each agent can be configured through environment variables:

- `AGENT_NAME` - Agent identifier
- `OLLAMA_MODEL` - LLM model to use (default: llama2)
- `USE_VOSK_STT` - Enable/disable Vosk STT (default: true)
- `USE_PIPER_TTS` - Enable/disable Piper TTS (default: true)
- `LIVEKIT_WORKER_MEMORY_WARN_MB` - Memory warning threshold (default: 4000)
- `LIVEKIT_WORKER_MEMORY_LIMIT_MB` - Memory limit (default: 5120)

## Dependencies

- **LiveKit Agents SDK** - Core functionality
- **Ollama** - Local LLM (via OpenAI-compatible API)
- **Vosk** - Local STT
- **Piper TTS** - Local TTS
- **Silero** - Voice Activity Detection

## Adding New Agents

To add a new agent:

1. Create a new class that inherits from `BaseAgent`
2. Implement the required abstract methods:
   - `initialize_agent()`
   - `handle_data_message()`
   - `setup_event_handlers()`
3. Use the factory pattern to create the agent
4. Add a startup script if needed

Example:
```python
class NewAgent(BaseAgent):
    async def initialize_agent(self) -> Agent:
        # Initialize your agent
        pass
    
    async def handle_data_message(self, data_packet) -> None:
        # Handle messages
        pass
    
    async def setup_event_handlers(self) -> None:
        # Set up event handlers
        pass

# Create using factory
entrypoint, request_fnc, prewarm = create_agent_factory(
    "new_agent", 
    NewAgent,
    {"voice": "en_US-custom"}
)
```

## File Structure

```
agents/
├── base_agent.py                    # Base class with common functionality
├── pt_assessment_agent_clean.py     # PT Assessment Agent
├── person_agent_clean.py            # Person/Patient Agent
├── prompts.py                       # Unified prompts
README.md                        # This file
├── README.md                        # This file
├── requirements.txt                 # Python dependencies
├── vosk_stt_provider.py            # Vosk STT implementation
├── piper_tts.py                    # Piper TTS implementation
├── local_providers.py              # Local STT/TTS alternatives
└── venv/                           # Virtual environment
```

## Troubleshooting

### Common Issues

1. **Port conflicts** - Each agent runs on a different port (8081, 8082)
2. **Missing dependencies** - Ensure Ollama, Piper TTS, and Vosk are running
3. **Memory issues** - Adjust memory limits in startup scripts
4. **Import errors** - Ensure you're running from the agents directory

### Dependencies Status

Check if required services are running:
```bash
# Check Ollama
curl http://localhost:11434/api/tags

# Check Piper TTS
curl http://localhost:5000/health

# Check Vosk (should be downloaded automatically)
ls ~/.cache/vosk-models/
```