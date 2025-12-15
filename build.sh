#!/bin/bash
set -x
PS4=' $LINENO: '
set -e

#podman pull --tls-verify=false localhost:5000/go-runtime
#podman pull --tls-verify=false localhost:5000/go-build

release_debug_server=''
release_debug_client=''

if [ "$1" = 'debug' ]; then
    release_debug_server=''
    release_debug_client=''
fi

exec="podman run --rm -v $PWD:$PWD -w $PWD -it go-build"

$exec go build -o iso8583router $release_debug_server
version='0.1.0'
podman build -v $PWD:$PWD -t rufs-iso8583router-go:$version ./
podman tag rufs-iso8583router-go:$version rufs-iso8583router-go:latest
echo "Build of containerized application image is done !"