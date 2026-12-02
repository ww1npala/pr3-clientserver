New-Item -ItemType Directory -Force -Path "certs" | Out-Null

openssl req -x509 -newkey rsa:2048 -nodes -keyout certs/ca.key -out certs/ca.crt -days 365 -subj "/CN=MyRootCA"

openssl req -newkey rsa:2048 -nodes -keyout certs/server.key -out certs/server.csr -subj "/CN=localhost"
Set-Content -Path "certs/server.ext" -Value "subjectAltName=DNS:localhost,IP:127.0.0.1" -Encoding Ascii
openssl x509 -req -in certs/server.csr -CA certs/ca.crt -CAkey certs/ca.key -CAcreateserial -out certs/server.crt -days 365 -extfile certs/server.ext
Remove-Item -Force "certs/server.ext"

openssl req -newkey rsa:2048 -nodes -keyout certs/client.key -out certs/client.csr -subj "/CN=dispatcher-agent-01"
openssl x509 -req -in certs/client.csr -CA certs/ca.crt -CAkey certs/ca.key -CAcreateserial -out certs/client.crt -days 365
