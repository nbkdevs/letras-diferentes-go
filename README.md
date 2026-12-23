# letras-diferentes-go

Pacote e CLI em Go para converter texto comum em [Letras Diferentes](https://fontedeletra.com/letras-diferentes/) usando caracteres Unicode (negrito, cursiva, gotica, monoespacada, circulada, pequena e mais), com molduras decorativas e normalizacao reversa.

Funciona 100% offline, sem dependencias externas.

## Instalacao

```bash
go get github.com/nbkdevs/letras-diferentes-go@v1.0.0
```

## Uso

```go
package main

import (
	"fmt"
	letras "github.com/nbkdevs/letras-diferentes-go"
)

func main() {
	styled, _ := letras.Stylize("Fonte de Letra", "negrito")
	fmt.Println(styled)                  // 𝐅𝐨𝐧𝐭𝐞 𝐝𝐞 𝐋𝐞𝐭𝐫𝐚
	fmt.Println(letras.Normalize(styled)) // Fonte de Letra
}
```

## Ferramenta online

Para gerar e copiar estilos direto no navegador, acesse [Letras Diferentes](https://fontedeletra.com/letras-diferentes/).

## Licenca

MIT

Documentação da API no [pkg.go.dev](https://pkg.go.dev/github.com/nbkdevs/letras-diferentes-go); documentação para assistentes de IA no [Context7](https://context7.com/nbkdevs/letras-diferentes).
