package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const monitoring = 3
const delay = 3

func main() {
	fmt.Println("Bem-vindo ao monitor de sites")
	// if-else não tem parenteses
	// if comando == 1 {
	// 	fmt.Println("Monitorando...")
	// } else if comando == 2 {
	// 	fmt.Println("Exibindo logs...")
	// } else if comando == 0 {
	// 	fmt.Println("Saindo...")
	// } else {
	// 	fmt.Println("Comando desconhecido")
	// }

	for {
		menu()

		comando := inputCommand()

		switch comando {
		case 1:
			initMonitoring()
		case 2:
			showLog()
		case 0:
			fmt.Println("Saindo...")
			os.Exit(0)
		default:
			fmt.Println("Comando desconhecido")
		}
	}
}

func menu() {
	fmt.Println("1 - Iniciar Monitoramento")
	fmt.Println("2 - Exibir Logs")
	fmt.Println("0 - Sair")
}

func inputCommand() int {
	//sempre começa com valor 0
	var comando int
	//modificador o tipo e o segundo é o endereço
	//fmt.Scanf("%d", &comando)

	//já sabendo o tipo
	fmt.Scan(&comando)

	return comando
}

func initMonitoring() {
	fmt.Println("Monitorando...")

	// var sites [4]string
	// sites[0] = "https://corecode.com.br"
	// for i := 1; i < len(sites); i++ {
	// 	sites[i] = fmt.Sprintf("https://corecode.com.br/%d", i)
	// }

	sites := readSites()

	for range monitoring {
		//forma moderna dando range do slice
		for _, site := range sites {
			testaSite(site)
		}
		time.Sleep(delay * time.Second)
		fmt.Println(" ")
	}

	fmt.Println(" ")
}

func testaSite(site string) {
	resp, err := http.Get(site)

	if err != nil {
		fmt.Println("Ocorreu um error:", err)
	}

	if resp.StatusCode == 200 {
		fmt.Println("Site:", site, "foi carregado com sucesso!")
		registerLog(site, true)
	} else {
		fmt.Println("Site:", site, "esta com problemas. Status Code:", resp.StatusCode)
		registerLog(site, false)
	}
}

func readSites() []string {

	var sites []string

	//<nil> é null
	//ponteiro
	file, err := os.Open("sites.txt")

	// file, err := os.ReadFile("sites.txt")

	// faz conversão string(file) -> array de bytes

	if err != nil {
		fmt.Println("Ocorreu um error:", err)
	}

	leitor := bufio.NewReader(file)
	for {

		//byte delimiter
		line, err := leitor.ReadString('\n')
		// = somente para var que já existe
		line = strings.TrimSpace(line)
		sites = append(sites, line)
		if err == io.EOF {
			break
		}

	}

	file.Close()

	return sites
}

func registerLog(site string, status bool) {
	file, err := os.OpenFile("log.txt", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0777)

	if err != nil {
		fmt.Println("Ocorreu um error:", err)
	}

	file.WriteString(time.Now().Format("02/01/2006 15:04:05") + " - " + site + "- online: " + strconv.FormatBool(status) + "\n")

	file.Close()
}

func showLog() {
	file, err := os.ReadFile("log.txt")

	if err != nil {
		fmt.Println("Ocorreu um error:", err)
	}

	fmt.Println(string(file))
}

/*
// exemplo de retorno com mais de um tipo
// quero usar somente um _, nome
func exampleManyReturn() (string, int) {
	nome := "Bruno"
	idade := 21
	return nome, idade
}

/*slice - List

nomes := []string{"nomes..."}
nomes = append(nomes, "newValue")
len - tamanho
cap - capacidade
*/
