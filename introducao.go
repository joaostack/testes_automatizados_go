package main

import (
	"fmt"
	"introducao_testes/enderecos"
)

func main() {
	tipoEndereco := enderecos.TipoDeEndereco("Rodovia Imigrantes")
	fmt.Println(tipoEndereco)
}
