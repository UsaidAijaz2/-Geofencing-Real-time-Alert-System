# Build stage
FROM node:18-alpine AS build

WORKDIR /app

# Set the backend URL for the frontend build
ENV VITE_API_BASE_URL=https://digestedly-halterlike-charlene.ngrok-free.dev

# Copy package files and install dependencies
COPY package*.json ./
RUN npm install

# Copy source code and build
COPY . .
RUN npm run build

# Production stage
FROM nginx:stable-alpine

# Copy build artifacts from build stage
COPY --from=build /app/dist /usr/share/nginx/html

# Expose port 80
EXPOSE 80

# Start Nginx
CMD ["nginx", "-g", "daemon off;"]
