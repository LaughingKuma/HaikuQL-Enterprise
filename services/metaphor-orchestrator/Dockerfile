# Multi-stage build for enterprise TypeScript service
FROM node:18-alpine AS builder

WORKDIR /app

# Dependencies first for better caching
COPY package*.json ./
RUN npm ci --only=production

# Copy source and build
COPY . .
RUN npm run build

# Final stage - minimal runtime
FROM node:18-alpine

WORKDIR /app

# Copy built application and dependencies
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/dist ./dist
COPY --from=builder /app/package.json ./
COPY --from=builder /app/../../packages/lexicon ./packages/lexicon

# Non-root user for security
RUN addgroup -g 1001 -S nodejs
RUN adduser -S nodejs -u 1001
USER nodejs

EXPOSE 50052 9103

CMD ["npm", "start"]