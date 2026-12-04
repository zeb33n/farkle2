#!/bin/bash

set -e

gcc -o cbot bot.c -lcjson
cp /lib64/libcjson.so.1 . 
podman build -t c_example .
rm libcjson.so.1
