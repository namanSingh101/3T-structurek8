#stage 1 : Build stage

FROM ubuntu:latest AS build

#installing dependencies
RUN apt-get update && apt-get install -y \
    golang \
    ca-certificates \
    curl \
    git \
    build-essential \
 && update-ca-certificates

#setting working dir
WORKDIR /app

COPY . .

#building server
RUN go build -o server


#stage 2 : RUn time
FROM ubuntu:latest

#installing dependencies
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=build  /app/server .

EXPOSE 5000

CMD [ "./server" ]