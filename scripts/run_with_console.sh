#!/bin/sh
docker run -it $(docker build -q -f ./docker/Dockerfile .)