# Go Expert - Desafio Multithreading

Este projeto disponibiliza um serviço de consulta de CEP, considerando o retorno mais rápido da requisição entre duas APIs distintas. 

## Pré-requisitos

- Instalação do Visual Studio Code (https://code.visualstudio.com/download)
- Instalação do Go (https://go.dev/doc/install)

## Procedimentos iniciais

- Baixar os arquivos do repositório GitHub a partir de https://github.com/kleb-hub/goexpert_desafio_multithreading.
- Abrir o conteúdo baixado a partir do Visual Studio Code.
- Abrir uma nova janela de terminal através do menu **Terminal -> New Terminal**
- Executar o comando "**go mod tidy**" para garantir a consistência das dependências utilizadas.

## Executando o programa

- Através do terminal aberto, executar o comando "**go run main.go**". Aguardar até que a mensagem **"Digite o CEP a ser pesquisado (sem hifen), ou 'sair' para encerrar:"**.

## Utilizando o programa

- Após a mensagem exibida acima, basta digitar o CEP a ser pesquisado, no formato XXXXXXX, sem hífen.
- Após a pesquisa, o programa retornará o resultado do endereço, a partir da requisição mais rápida retornada entre as APIs BrasilAPI e ViaCEP, e exibirá o retorno no console.
- Após o retorno, é possível continuar a execução pesquisando um novo CEP.
- Para finalizar o programa, deve-se digitar o comando 'sair'.

