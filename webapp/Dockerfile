FROM node:22-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY . .
ARG VITE_SHOP_NAME=Магазин
ARG VITE_PAYMENT_MINUTES=15
ENV VITE_SHOP_NAME=${VITE_SHOP_NAME} VITE_PAYMENT_MINUTES=${VITE_PAYMENT_MINUTES}
RUN npm run build

FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
