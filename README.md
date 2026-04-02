# Ratimbum DB

## Introdução

Guarde seus dados em cache como se fosse mágica e de maneira leve, com  suporte  total para chamadas http e containers.

Esse projeto foi feito com finalidade educacional, não sendo aconselhavel o uso do mesmo em ambiente produtivos. Para esse cenário, Recomendo o Redis e o MemCached.


## Subindo o Mini Banco de Dados 


### Rodando a partir do código fonte

Se você prefere rodar o  programa, usando o código fonte, execute os seguintes passos:

1. Execute o comando go build para gerar o binário:

```sh
go build -o ratimbum-db cmd/main.go 
```

2. Conceda as permissões para o executável:

```sh
chmod +x ./ratimbum-db
```

3. Rode o executável no terminal:

```sh
./ratimbum-db
```

4. Teste, executando a seguinte a requisição pelo CURL:

```sh
curl --request GET \
  --url 'http://localhost:4590/get-item?key=tamandua' 
```

Se retornar um status code 404, significa que o banco de dados está rodando e pronto para utilizar, por mais contraditório que pareça;


### Rodando a partir da imagem docker 

1. Execute o comando docker pull para baixar a imagem:

```sh
docker pull israelsz13/ratimbum-db:0.0.1
```

2. Rode o Container com a imagem baixada

```sh
docker run -p 4590:4590 -d israelsz13/ratimbum-db:0.0.1
```

3. Teste, executando a seguinte a requisição pelo CURL:

```sh
curl --request GET \
  --url 'http://localhost:4590/get-item?key=tamandua' 
```

Se retornar um status code 404, significa que o banco de dados está rodando e pronto para utilizar, por mais contraditório que pareça;


### DISCLAIMER

Esse produto não tem nenhuma ligação com a TV Cultura e da Fundação Padre Anchieta, é somente uma forma de homenagem e utilização da palavra, devido a sua sonoridade.


