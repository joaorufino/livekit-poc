#!/bin/bash
set -e

echo "🏥 Setting up Sword Health PT Assessment Agent"
echo "============================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if running on supported OS
check_os() {
    if [[ "$OSTYPE" == "linux-gnu"* ]]; then
        OS="linux"
    elif [[ "$OSTYPE" == "darwin"* ]]; then
        OS="mac"
    else
        print_error "Unsupported OS: $OSTYPE"
        exit 1
    fi
    print_success "Detected OS: $OS"
}

# Install Ollama
install_ollama() {
    print_status "Installing Ollama..."
    
    if command -v ollama &> /dev/null; then
        print_success "Ollama already installed"
    else
        curl -fsSL https://ollama.com/install.sh | sh
        print_success "Ollama installed"
    fi
}

# Install system dependencies
install_system_deps() {
    print_status "Installing system dependencies..."
    
    if [[ "$OS" == "linux" ]]; then
        # Check if apt is available
        if command -v apt-get &> /dev/null; then
            sudo apt-get update
            sudo apt-get install -y espeak-ng ffmpeg python3-dev
        elif command -v yum &> /dev/null; then
            sudo yum install -y espeak-ng ffmpeg python3-devel
        elif command -v dnf &> /dev/null; then
            sudo dnf install -y espeak-ng ffmpeg python3-devel
        else
            print_warning "Please install espeak-ng and ffmpeg manually"
        fi
    elif [[ "$OS" == "mac" ]]; then
        if command -v brew &> /dev/null; then
            brew install espeak ffmpeg
        else
            print_warning "Please install Homebrew and run: brew install espeak ffmpeg"
        fi
    fi
}

# Create Python virtual environment
setup_python() {
    print_status "Setting up Python environment..."
    
    if command -v python3 &> /dev/null; then
        python3 -m venv venv
        source venv/bin/activate
        
        print_status "Installing Python packages..."
        pip install --upgrade pip
        pip install -r requirements.txt
        
        print_success "Python environment ready"
    else
        print_error "Python 3 not found. Please install Python 3.10 or later"
        exit 1
    fi
}

# Download and setup Ollama models
setup_ollama_models() {
    print_status "Setting up Ollama models..."
    
    # Start Ollama in background if not running
    if ! pgrep -x "ollama" > /dev/null; then
        print_status "Starting Ollama server..."
        ollama serve &
        sleep 3
    fi
    
    print_status "Pulling Llama2 model (this may take a while)..."
    ollama pull llama2
    
    print_status "Pulling Mistral model (faster alternative)..."
    ollama pull mistral
    
    # Optional medical model if available
    print_status "Checking for medical models..."
    if ollama pull medllama2 2>/dev/null; then
        print_success "Medical Llama2 model installed"
    else
        print_warning "Medical model not available, using general models"
    fi
    
    # List available models
    echo
    print_success "Available models:"
    ollama list
}

# Create environment file
create_env_file() {
    print_status "Creating environment configuration..."
    
    cat > .env << EOF
# LiveKit Configuration (for local development)
LIVEKIT_API_KEY=devkey
LIVEKIT_API_SECRET=secret
LIVEKIT_URL=ws://localhost:7880

# Ollama Configuration (local)
OLLAMA_BASE_URL=http://localhost:11434
OLLAMA_MODEL=llama2

# Optional: Set to true to use cloud services instead
USE_CLOUD_SERVICES=false
EOF
    
    print_success "Environment file created (.env)"
}

# Test the setup
test_setup() {
    print_status "Testing setup..."
    
    # Test Ollama
    if curl -s http://localhost:11434/api/tags > /dev/null; then
        print_success "Ollama is running"
    else
        print_warning "Ollama may not be running. Start with: ollama serve"
    fi
    
    # Test espeak
    if command -v espeak-ng &> /dev/null; then
        print_success "Text-to-speech available"
    else
        print_warning "espeak-ng not found. Install for better TTS"
    fi
    
    # Test Python packages
    if source venv/bin/activate && python -c "import livekit.agents" 2>/dev/null; then
        print_success "LiveKit agents installed"
    else
        print_warning "Python packages may need reinstalling"
    fi
}

# Main installation flow
main() {
    echo
    print_status "Starting setup process..."
    
    check_os
    install_system_deps
    install_ollama
    setup_python
    setup_ollama_models
    create_env_file
    test_setup
    
    echo
    print_success "🎉 Setup complete!"
    echo
    echo "Next steps:"
    echo "1. Make sure LiveKit server is running:"
    echo "   docker run --rm -p 7880:7880 -p 7881:7881 -p 7882:7882/udp livekit/livekit-server --dev"
    echo
    echo "2. Make sure Ollama is running:"
    echo "   ollama serve"
    echo
    echo "3. Start the PT Assessment Agent:"
    echo "   source venv/bin/activate"
    echo "   python pt_assessment_agent.py"
    echo
    echo "4. Open your web app and click 'AI PT Assessment'"
    echo
    print_success "Ready for local AI-powered physical therapy assessments! 🏥🤖"
}

# Run main function
main "$@"