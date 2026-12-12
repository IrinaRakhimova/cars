FROM node:22-bookworm-slim
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci --omit=dev
COPY data.json main.js ./
COPY img ./img
CMD ["node", "main.js"]
