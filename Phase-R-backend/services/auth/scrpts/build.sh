export DOCKER_NAME=rest_server
export DOCKER_TAG=${1}

echo "Building docker image " ${DOCKER_NAME} ${DOCKER_TAG}
make 
echo "Docker build sucessfully"