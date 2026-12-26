package docker

type Dockerfile struct {
	Node            string
	NodeWithDataEnv string
	FE              string
}

const nodeBase = `FROM node:22-alpine

WORKDIR /app

COPY . .

RUN mkdir config

EXPOSE 3000

`

var DockerfileStr = Dockerfile{
	Node: nodeBase + "CMD cd config && exec node ../sub-store.bundle.js",

	NodeWithDataEnv: nodeBase + "ENV SUB_STORE_DATA_BASE_PATH=/app/config\n\nCMD [\"node\", \"sub-store.bundle.js\"]",

	FE: `FROM nginx:alpine

WORKDIR /app
COPY dist.zip /app/
RUN unzip dist.zip -d /app && mv /app/dist /app/www && rm dist.zip
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]`,
}

const FrontendNginxConf = `server {
    listen 80;
    server_name localhost;

    root /app/www;
    index index.html index.htm;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location ~* \.(?:ico|css|js|gif|jpe?g|png|woff|woff2|eot|ttf|svg)$ {
        expires 30d;
        add_header Cache-Control "public, max-age=2592000";
        access_log off;
    }

    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml application/xml+rss text/javascript;
    gzip_min_length 1000;
    gzip_disable "MSIE [1-6]\.";

    access_log /var/log/nginx/access.log;
    error_log /var/log/nginx/error.log;
}
`
