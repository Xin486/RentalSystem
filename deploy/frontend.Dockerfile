FROM node:24-bookworm-slim AS build
WORKDIR /work
COPY frontend/package*.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build
FROM nginx:stable-alpine
COPY deploy/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /work/dist/ /usr/share/nginx/html/
