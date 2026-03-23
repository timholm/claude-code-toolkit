FROM node:22-slim

# Install system dependencies
RUN apt-get update && apt-get install -y --no-install-recommends \
    curl \
    git \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# Install Claude CLI globally
RUN npm install -g @anthropic-ai/claude-code

# Create non-root user
RUN groupadd -g 1000 claude && useradd -u 1000 -g claude -m -s /bin/bash claude

# Copy supervisor files
COPY CLAUDE.md /opt/supervisor/CLAUDE.md
COPY supervisor.sh /opt/supervisor/supervisor.sh
RUN chmod +x /opt/supervisor/supervisor.sh

# Set up workspace
RUN mkdir -p /workspace /home/claude/.claude && chown -R claude:claude /workspace /home/claude/.claude

USER claude
WORKDIR /workspace

ENV HOME=/home/claude
ENV SUPERVISOR_CLAUDE_MD=/opt/supervisor/CLAUDE.md
ENV CLAUDE_DIR=/home/claude/.claude
ENV WORKCENTER_API=http://dashboard:8080
ENV CYCLE_INTERVAL=30

ENTRYPOINT ["/opt/supervisor/supervisor.sh"]
