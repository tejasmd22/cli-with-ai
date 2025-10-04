# Great CLI – AI-Integrated Command Line Tool

**Great CLI** is a lightweight, AI-integrated command-line tool that greets users and can optionally display the current date and/or time.
It supports both **structured commands** (with flags) and **natural language prompts** parsed by AI via Hugging Face’s OpenAI-compatible Chat Completions endpoint.

---

## 🚀 Features

* 👋 Greet by name with customizable output
* 📅 Show current date (`-d`, `--date`)
* ⏰ Show current time (`-t`, `--time`)
* 🤖 Natural-language prompt mode for conversational interaction
* 🔗 AI parsing via Hugging Face Inference Providers (free tier supported)
* 🛠️ Regex fallback when AI is unavailable
* 🔄 Dual interface – structured commands **or** natural language

---

## 📦 Installation

```bash
# Clone the repository
git clone https://github.com/your-org/great-cli.git
cd great-cli

# Build the binary
go build -o great

# Make it executable (Linux/macOS)
chmod +x great

# Optional: Add to PATH
cp great /usr/local/bin/
```

---

## 🎯 Usage

```bash
great [flags] [name|prompt]
```

### Flags

* `-d, --date` → Show current day
* `-t, --time` → Show current time
* `-h, --help` → Show help information

---

## 📋 Structured Command Examples

```bash
# Simple greeting
great Tejas
# Output: Hello Tejas

# Greeting with date
great Tejas -d
# Output: Hello Tejas - It's Friday

# Greeting with time
great Tejas -t
# Output: Hello Tejas - It's 11:30 AM

# Greeting with both date and time
great Tejas -d -t
# Output: Hello Tejas - It's Friday 11:30 AM
```

---

## 🤖 Natural-Language Prompt Examples

```bash
# Natural language queries (requires API token)
great "My name is Tejas, what's the current day and time?"
# Output: Hello Tejas - It's Friday 11:30 AM

great "Hello, I'm Sarah, show me what day it is"
# Output: Hello Sarah - It's Friday

great "Hi, call me Mike, what time is it now?"
# Output: Hello Mike - It's 11:30 AM
```

AI will parse the intent and respond accordingly.

---

## 🔑 Token Setup (Required for Natural Language Mode)

You’ll need a **Hugging Face token** to authenticate your requests.
Create one by visiting [your token settings](https://huggingface.co/settings/tokens/new?ownUserPermissions=inference.serverless.write&tokenType=fineGrained) and generating a **fine-grained token** with **“Make calls to Inference Providers”** permissions.

Then export it as an environment variable:

```bash
export HUGGINGFACE_API_TOKEN=hf_your_token_here
```

Test with:

```bash
great "My name is Alex, what is the current day and time?"
```

📚 Reference: [Hugging Face Inference Providers Docs](https://huggingface.co/docs/inference-providers/en/index)

---

## ⚙️ Deployment Options

For production-ready setups

### 🌐 Proxy/Backend API (Most Secure)

* **Architecture:**

```
CLI Tool → Your API Server → AI Service (OpenAI/HF)
           (User Auth)      (Your API Keys)
```

✅ Complete security, centralized billing, logging, rate limiting
❌ Higher infra & maintenance overhead

Why Proxy Is a Good Method?

Using a proxy server is often the most secure and user-friendly option:

The API key for the AI model is managed in one place (the backend) instead of exposing it to every CLI user.

When the CLI detects a natural-language prompt, it can simply send the request to your proxy. The proxy then calls the integrated Chat Completion API and returns the response back to the CLI.

In this use case, only one API call (chat completion) is needed, so no user authentication or extra steps are required.

The responsibility lies with the CLI owner/maintainer to handle the API key securely and provide a smooth experience for end-users.

This approach makes the CLI easier for users, since they don’t have to configure API tokens themselves.

---

## 💡 Extra UX Enhancement

Instead of failing on incorrect prompts/commands, the CLI can suggest:

```
Your input couldn’t be processed. Try --help for usage details.
```

---

## 🌟 Why AI-Integrated CLIs Matter

In 2025, users prefer **natural language** over memorizing syntax.

### Traditional CLI

```bash
find /var/log -name "*.log" -mtime -1 -type f
grep -r "ERROR" /var/log --include="*.log" | head -20
```

### AI-Enhanced CLI

```bash
great "find all log files from yesterday with errors"
```

The AI automatically converts the intent into the correct command.

---

## 🚀 Getting Started

1. Clone and build the repository
2. Get a free Hugging Face token (no billing required)
3. Export it as `HUGGINGFACE_API_TOKEN`
4. Try structured commands and natural-language prompts
5. Monitor usage in the Hugging Face dashboard

### Quick Test

```bash
export HUGGINGFACE_API_TOKEN=hf_your_token
great Tejas -d -t
great "My name is Alex, what time is it?"
```

---