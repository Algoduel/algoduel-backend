// Command openapi записывает описание HTTP-интерфейса в файл.
package main

import (
	"log"
	"os"

	"github.com/algoduel/algoduel-backend/internal/httpapi"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: openapi <output file>")
	}
	spec, err := httpapi.OpenAPI()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(os.Args[1], spec, 0o644); err != nil {
		log.Fatal(err)
	}
}
