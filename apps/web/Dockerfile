# =============================================================================
# TrendMerch Web — Multi-stage Dockerfile
# =============================================================================
# Uses Next.js standalone output for a minimal production image.
# See: https://nextjs.org/docs/app/api-reference/config/next-config-js/output
# =============================================================================

# ---------------------------------------------------------------------------
# Stage 1 — Install dependencies
# ---------------------------------------------------------------------------
FROM node:22-alpine AS deps

WORKDIR /app

# Install dependencies based on the lockfile
COPY package.json package-lock.json ./
RUN npm ci

# ---------------------------------------------------------------------------
# Stage 2 — Build the application
# ---------------------------------------------------------------------------
FROM node:22-alpine AS build

WORKDIR /app

COPY --from=deps /app/node_modules ./node_modules
COPY . .

# NEXT_PUBLIC_* vars must be available at build time since they are inlined
# into the client JS bundle. Pass them via --build-arg in docker-compose.
ARG NEXT_PUBLIC_API_BASE_URL
ARG NEXT_PUBLIC_SITE_URL

ENV NEXT_PUBLIC_API_BASE_URL=$NEXT_PUBLIC_API_BASE_URL
ENV NEXT_PUBLIC_SITE_URL=$NEXT_PUBLIC_SITE_URL

# Build produces .next/standalone with a self-contained server.js
RUN npm run build

# ---------------------------------------------------------------------------
# Stage 3 — Production runner
# ---------------------------------------------------------------------------
FROM node:22-alpine AS runner

WORKDIR /app

ENV NODE_ENV=production

# Don't run as root
RUN addgroup --system --gid 1001 nodejs
RUN adduser --system --uid 1001 nextjs

# Copy the standalone server and its traced dependencies
COPY --from=build /app/.next/standalone ./

# Copy static assets that standalone doesn't include automatically
COPY --from=build /app/public ./public
COPY --from=build /app/.next/static ./.next/static

# Set correct ownership
RUN chown -R nextjs:nodejs /app

USER nextjs

# Next.js collects telemetry by default — disable it in production
ENV NEXT_TELEMETRY_DISABLED=1

# Bind to all interfaces so Docker can route traffic into the container
ENV HOSTNAME=0.0.0.0
ENV PORT=3000

EXPOSE 3000

CMD ["node", "server.js"]
