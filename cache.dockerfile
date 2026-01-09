FROM node:22-alpine

ENV PNPM_HOME="/pnpm"
ENV PATH="$PNPM_HOME:$PATH"
ENV CI="true"
RUN corepack enable \
    && pnpm config set store-dir /pnpm/.pnpm-store \
    && pnpm install -g vercel \
    && vercel telemetry disable