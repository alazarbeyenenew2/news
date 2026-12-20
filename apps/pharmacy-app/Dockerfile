# Build context is the repo ROOT (see docker-compose.yml).
FROM node:22-alpine AS deps
RUN corepack enable
WORKDIR /app
COPY pnpm-workspace.yaml package.json pnpm-lock.yaml ./
COPY packages/shared/package.json packages/shared/package.json
COPY apps/pharmacy-app/package.json apps/pharmacy-app/package.json
RUN pnpm install --frozen-lockfile

FROM node:22-alpine AS build
RUN corepack enable
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY --from=deps /app/apps/pharmacy-app/node_modules ./apps/pharmacy-app/node_modules
COPY pnpm-workspace.yaml package.json pnpm-lock.yaml ./
COPY packages/shared ./packages/shared
COPY apps/pharmacy-app ./apps/pharmacy-app
ARG NEXT_PUBLIC_API_BASE
ARG NEXT_PUBLIC_TILE_URL
ENV NEXT_PUBLIC_API_BASE=$NEXT_PUBLIC_API_BASE \
    NEXT_PUBLIC_TILE_URL=$NEXT_PUBLIC_TILE_URL \
    NEXT_TELEMETRY_DISABLED=1
RUN pnpm --filter pharmacy-app build

FROM node:22-alpine AS runner
WORKDIR /app
ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    HOSTNAME=0.0.0.0 \
    PORT=3000
RUN addgroup -g 1001 nodejs && adduser -u 1001 -G nodejs -S nextjs
COPY --from=build /app/apps/pharmacy-app/.next/standalone ./
COPY --from=build /app/apps/pharmacy-app/.next/static ./apps/pharmacy-app/.next/static
USER nextjs
EXPOSE 3000
CMD ["node", "apps/pharmacy-app/server.js"]
