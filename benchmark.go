// benchmark.go (versão corrigida)
package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const dataDir = "./sample_data"

func buildXML(parts []string) string {
	// Usar strings.Builder é a forma mais eficiente de construir strings em Go
	var builder strings.Builder
	builder.WriteString(`<?xml version="1.0" encoding="UTF-8"?><cte>`)
	builder.WriteString(fmt.Sprintf("<id>%s</id>", parts[0]))
	builder.WriteString(fmt.Sprintf("<remetente>%s</remetente>", parts[1]))
	builder.WriteString(fmt.Sprintf("<destinatario>%s</destinatario>", parts[2]))
	builder.WriteString(fmt.Sprintf("<origem>%s</origem>", parts[3]))
	builder.WriteString(fmt.Sprintf("<destino>%s</destino>", parts[4]))
	builder.WriteString(fmt.Sprintf("<valor>%s</valor>", parts[5]))
	builder.WriteString(fmt.Sprintf("<obs>%s</obs>", parts[6]))
	builder.WriteString(`</cte>`)
	return builder.String()
}

func main() {
	files, err := ioutil.ReadDir(dataDir)
	if err != nil {
		panic(err)
	}

	start := time.Now()

	for _, file := range files {
		filePath := filepath.Join(dataDir, file.Name())
		content, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		// A operação principal que estamos medindo!
		parts := strings.Split(string(content), ",")
		_ = buildXML(parts) // O resultado é descartado para focar no custo da operação
	}

	duration := time.Since(start)
	fmt.Printf("Go processou e construiu XML para %d arquivos em %s\n", len(files), duration)
}