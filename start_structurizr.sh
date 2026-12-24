#!/bin/bash
docker run -it --rm --user $(id -u):$(id -g) -p 8081:8080 -v /home/merlin/Projects/about-me/structurizr:/usr/local/structurizr structurizr/structurizr local
