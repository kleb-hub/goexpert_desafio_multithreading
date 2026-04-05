package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type Endereco struct {
	Cep        string
	Logradouro string
	Bairro     string
	Cidade     string
	Estado     string
}

func (e Endereco) Completo() string {
	return fmt.Sprintf("CEP: %s-%s | Logradouro: %s | Bairro: %s | Cidade: %s | Estado: %s",
		e.Cep[:5], e.Cep[5:], e.Logradouro, e.Bairro, e.Cidade, e.Estado)
}

type ViaCEP struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
}

type BrasilAPI struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
	Service      string `json:"open-cep"`
}

func main() {

	for {
		log.Println("Digite o CEP a ser pesquisado (sem hifen), ou 'sair' para encerrar: ")

		var entrada string
		fmt.Scanln(&entrada)

		if entrada == "sair" {
			fmt.Println("Encerrando o programa...")
			break
		}

		request1 := make(chan Endereco)
		request2 := make(chan Endereco)

		log.Printf("Pesquisando o CEP %s ...", entrada)

		go Consume_ViaCEP(request1, entrada)
		go Consume_BrasilAPI(request2, entrada)

		select {
		case endereco := <-request1:
			fmt.Println("Endereço obtido (pelo serviço ViaCEP): ", endereco.Completo())

		case endereco := <-request2:
			fmt.Println("Endereço obtido (pelo serviço BrasilAPI): ", endereco.Completo())

		case <-time.After(1 * time.Second):
			println("O tempo limite de pesquisa foi excedido. Tente novamente.")
		}
	}
}

func Consume_ViaCEP(channel chan Endereco, cep_entrada string) {

	req, err := http.Get("http://viacep.com.br/ws/" + cep_entrada + "/json/")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Houve um erro ao realizar a requisição ao serviço ViaCEP: %v\n", err)
	}
	defer req.Body.Close()

	res, err := io.ReadAll(req.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Houve um erro ao ler resposta do serviço ViaCEP: %v\n", err)
	}

	var data ViaCEP
	err = json.Unmarshal(res, &data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Houve um erro ao fazer a leitura da resposta do serviço ViaCEP: %v\n", err)
	}

	endereco := Endereco{
		Cep:        data.Cep,
		Logradouro: data.Logradouro,
		Bairro:     data.Bairro,
		Cidade:     data.Localidade,
		Estado:     data.Uf,
	}
	channel <- endereco
}

func Consume_BrasilAPI(channel chan Endereco, cep_entrada string) {

	req, err := http.Get("https://brasilapi.com.br/api/cep/v1/" + cep_entrada)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Houve um erro ao realizar a requisição ao serviço BrasilAPI: %v\n", err)
	}
	defer req.Body.Close()

	res, err := io.ReadAll(req.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Houve um erro ao ler resposta do serviço BrasilAPI: %v\n", err)
	}

	var data BrasilAPI
	err = json.Unmarshal(res, &data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Houve um erro ao fazer a leitura da resposta do serviço BrasilAPI: %v\n", err)
	}

	endereco := Endereco{
		Cep:        data.Cep,
		Logradouro: data.Street,
		Bairro:     data.Neighborhood,
		Cidade:     data.City,
		Estado:     data.State,
	}
	channel <- endereco
}
