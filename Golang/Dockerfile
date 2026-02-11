# Base image for building the go project
FROM golang:1.23-alpine AS build

# Updates the repository and installs git
#RUN apk update && apk upgrade && \
 #   apk add --no-cache git

# Switches to /tmp/app as the working directory, similar to 'cd'
WORKDIR /app

## If you have a go.mod and go.sum file in your project, uncomment lines 13, 14, 15

COPY go.mod .
COPY go.sum .

RUN go mod download
#COPY *.go . /
COPY . .

# Builds the current project to a binary file called api
# The location of the binary file is /tmp/app/out/api
RUN GOOS=linux go build -o ./out/task-management-service-go-backend .

#########################################################

# The project has been successfully built and we will use a
# lightweight alpine image to run the server 
FROM alpine:latest

# Adds CA Certificates to the image
RUN apk add ca-certificates
RUN apk add --no-cache tzdata
# Copies the binary file from the BUILD container to /app folder
COPY --from=build /app/out/task-management-service-go-backend /app/task-management-service-go-backend

# Switches working directory to /app
WORKDIR "/app"

#COPY --from=build /app/task-management-service-go-backend /app
COPY .env /app
#COPY docs ./docs/
#COPY assets ./assets/
COPY templates ./templates/
COPY logs ./logs/
COPY config ./config/
COPY storage ./storage/
ENV TZ=Asia/Kolkata

# Exposes the 5000 port from the container
EXPOSE 7071
# Runs the binary once the container starts
CMD ["./task-management-service-go-backend"]
