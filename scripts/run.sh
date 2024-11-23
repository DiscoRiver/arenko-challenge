#!/bin/sh
docker run $(docker build -q -f ./docker/Dockerfile .)