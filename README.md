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

## Related Packages & Mirrors

The same Unicode text tools are also available on these pages:

- GitHub: [letras-diferentes](https://github.com/nbkdevs/letras-diferentes) (JavaScript library and CLI), [letras-diferentes-go](https://github.com/nbkdevs/letras-diferentes-go) (Go package and CLI), [nomes-personalizados](https://github.com/nbkdevs/nomes-personalizados) (Rust crate and PHP package), [fontes-para-instagram](https://github.com/nbkdevs/fontes-para-instagram) and [espaco-invisivel](https://github.com/nbkdevs/espaco-invisivel)
- Editors and docs: [VS Code Marketplace extension](https://marketplace.visualstudio.com/items?itemName=nbkdevs.letras-diferentes) and [Context7 documentation](https://context7.com/nbkdevs/letras-diferentes)
- Package registries: [Dart package on pub.dev](https://pub.dev/packages/letras_diferentes), [Go module on pkg.go.dev](https://pkg.go.dev/github.com/nbkdevs/letras-diferentes-go) and [.NET package on NuGet](https://www.nuget.org/packages/FonteDeLetra.NomesPersonalizados)
- Mirrors: [GitLab mirror](https://gitlab.com/nbkdevs/letras-diferentes) and [Bitbucket mirror](https://bitbucket.org/nbkdevs/nomes-personalizados)
- npm stats: [npm trends](https://npmtrends.com/letras-diferentes) and [npm.io](https://npm.io/package/letras-diferentes)

Online generator: [Letras Diferentes](https://fontedeletra.com/letras-diferentes/).
