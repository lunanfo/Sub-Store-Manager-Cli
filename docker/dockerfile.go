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
	Node: nodeBase + "CMD cd config && node ../sub-store.bundle.js",

	NodeWithDataEnv: nodeBase + "CMD SUB_STORE_DATA_BASE_PATH=/app/config node sub-store.bundle.js",

	FE: `FROM nginx:alpine

WORKDIR /app
COPY dist.zip /app/
RUN unzip dist.zip -d /app && mv /app/dist /app/www && rm dist.zip
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]`,
}
