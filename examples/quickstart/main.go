// Command quickstart generates one image: FRAMEMERE_API_KEY=sk-... go run ./examples/quickstart
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/TokPort/tokport-go"
)

func main() {
	key := os.Getenv("FRAMEMERE_API_KEY")
	if key == "" {
		key = os.Getenv("TOKPORT_API_KEY")
	}
	client, err := tokport.NewClient(key)
	if err != nil {
		log.Fatal(err)
	}
	out, err := client.Run(context.Background(), tokport.ModelGptImage2, tokport.Input{"prompt": "a lighthouse at dusk, watercolor", "size": "1024x1024"}, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(out.Image.Data[0].URL)
}
