# =========================
# Stage 1 — Build
# =========================

FROM node:22-alpine AS builder

WORKDIR /app

COPY package.json package-lock.json ./

RUN npm ci

COPY . .

# Vite writes these values into the bundle, so only public values belong here.
ARG VITE_CLERK_PUBLISHABLE_KEY
ARG VITE_API_URL=http://localhost:8080

RUN npm run build


# =========================
# Stage 2 — Runtime
# =========================

# Official NGINX image that runs without root and listens on 8080.
FROM nginxinc/nginx-unprivileged:1.31-alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf

COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 8080
