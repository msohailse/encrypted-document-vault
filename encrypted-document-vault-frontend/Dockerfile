FROM node:24.2.0 AS builder

WORKDIR /app

# Install Angular CLI globally
RUN npm install -g @angular/cli@20.0.3

# Copy package files and install dependencies
COPY package.json package-lock.json* ./
RUN npm install

# Copy the rest of the source code
COPY . .

# Build the Angular app for production
RUN ng build --configuration production

# Use nginx to serve the built app
FROM nginx:alpine

# Copy the built app to nginx
COPY --from=builder /app/dist/encrypted-document-vault-frontend/browser /usr/share/nginx/html

# Create nginx configuration for Angular
RUN echo $'\n\
server {\n\
    listen 80;\n\
    server_name localhost;\n\
    root /usr/share/nginx/html;\n\
    index index.html;\n\
    location / {\n\
        try_files $uri $uri/ /index.html;\n\
    }\n\
}' > /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
