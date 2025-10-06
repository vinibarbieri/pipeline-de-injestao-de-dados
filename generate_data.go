// generate_data.go (versão corrigida)
package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const numFiles = 900000
const dataDir = "./sample_data"
const obsLength = 600 // Aumenta o tamanho da string para perto de 700 caracteres

var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 ")

func randString(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	fmt.Printf("Gerando %d arquivos de amostra (string genérica)...\n", numFiles)
	os.MkdirAll(dataDir, os.ModePerm)

	for i := 0; i < numFiles; i++ {
		// Dados simulados
		cteID := fmt.Sprintf("%d", rand.Int63())
		remetenteCNPJ := "11222333000144"
		destinatarioCNPJ := "55666777000188"
		cidadeOrigem := "SAO PAULO"
		cidadeDestino := "RIO DE JANEIRO"
		valorCarga := fmt.Sprintf("%.2f", 5000.00+rand.Float64()*10000.0)
		observacoes := randString(obsLength)

		// Junta tudo em uma única string separada por vírgula
		line := strings.Join([]string{
			cteID, remetenteCNPJ, destinatarioCNPJ,
			cidadeOrigem, cidadeDestino, valorCarga, observacoes,
		}, ",")

		filePath := filepath.Join(dataDir, fmt.Sprintf("file_%d.txt", i))
		os.WriteFile(filePath, []byte(line), 0644)

		if (i+1)%10000 == 0 {
			fmt.Printf("... %d arquivos gerados\n", i+1)
		}
	}
	fmt.Println("Geração de dados concluída!")
}