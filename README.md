# Clima por CEP

API HTTP em Go que recebe um CEP brasileiro, consulta a cidade no ViaCEP e busca a temperatura atual no Open-Meteo. O serviço não exige chave de API.

## URL no Cloud Run

Ainda não publicado. O endereço será adicionado depois que o repositório for criado e o deploy for realizado.

## API

`POST /`

```json
{"cep":"01001000"}
```

Resposta `200 OK`:

```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.5
}
```

- `422 Unprocessable Entity`: `{"message":"invalid zipcode"}` para CEP fora do formato de oito dígitos.
- `404 Not Found`: `{"message":"can not find zipcode"}` quando o ViaCEP não encontra o CEP.
- `500 Internal Server Error`: falha em um serviço externo.

As conversões seguem o enunciado: `F = C × 1.8 + 32` e `K = C + 273`.

## Rodar localmente

Requer Go 1.23 ou superior:

```sh
go run .
```

O servidor escuta na porta `8080` por padrão. A porta pode ser configurada pela variável `PORT`.

Exemplo de requisição:

```sh
curl -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{"cep":"01001000"}'
```

## Testes

```sh
go test ./...
```

Os testes cobrem as conversões, os códigos de resposta da API e as requisições HTTP aos provedores externos usando servidores locais de teste.

## Docker

Na pasta do projeto:

```sh
docker build -t clima-cep .
docker run --rm -p 8080:8080 clima-cep
```

Envie a mesma requisição `curl` acima para testar o container.

## Deploy no Cloud Run

Com o `gcloud` configurado e o Artifact Registry/Cloud Build habilitado no projeto Google Cloud:

```sh
gcloud run deploy clima-cep \
  --source . \
  --region southamerica-east1 \
  --allow-unauthenticated
```

Após o deploy, adicione a URL exibida pelo comando na seção “URL no Cloud Run” acima.
