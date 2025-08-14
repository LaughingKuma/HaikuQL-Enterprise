# Multi-stage build for enterprise TypeScript service
FROM node:18-alpine AS builder

WORKDIR /app

# Copy packages for lexicon
COPY packages ./packages

# Copy and build metaphor orchestrator service
COPY services/metaphor-orchestrator ./services/metaphor-orchestrator
WORKDIR /app/services/metaphor-orchestrator

# Install dependencies and build
RUN npm ci --only=production
RUN npm run build

# Final stage - minimal runtime
FROM node:18-alpine

WORKDIR /app

# Copy built application and dependencies
COPY --from=builder /app/services/metaphor-orchestrator/node_modules ./node_modules
COPY --from=builder /app/services/metaphor-orchestrator/dist ./dist
COPY --from=builder /app/services/metaphor-orchestrator/package.json ./
COPY --from=builder /app/packages/lexicon ./packages/lexicon

# Non-root user for security
RUN addgroup -g 1001 -S nodejs
RUN adduser -S nodejs -u 1001
USER nodejs

EXPOSE 50052 9103

CMD ["npm", "start"]