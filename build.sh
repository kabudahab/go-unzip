docker build . -t go-unzip
docker create --name go-unzip go-unzip
docker cp go-unzip:/usr/local/bin/go-unzip .
docker rm go-unzip