#!/bin/sh

set -e

IMAGES=""

for i in ${IMAGES}; do
    echo "Pulling image: ${i}"
    podman pull ${i}
done

exit 0
