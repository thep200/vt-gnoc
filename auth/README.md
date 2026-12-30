# Authorization Service

## Generate public/private key

### MACOS

```sh
openssl genrsa -out private_key.pem 2048
openssl rsa -in private_key.pem -pubout -out public_key.pem

cat private_key.pem | base64 | tr -d '\n' > private_base64.txt
cat public_key.pem | base64 | tr -d '\n' > public_base64.txt
```
