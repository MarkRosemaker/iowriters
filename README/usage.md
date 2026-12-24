```sh
go get github.com/MarkRosemaker/iowriters
```

This downloads a file and says how far it is after every 10 MB:

```go
package main

import (
	"io"
	"log"
	"net/http"
	"os"

	"github.com/MarkRosemaker/iowriters/bytesprogress"
)

func main() {
	if err := download("https://go.dev/dl/go1.27.5.src.tar.gz", "go.tar.gz"); err != nil {
		log.Fatal(err)
	}
}

func download(url, path string) error {
	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	progress := bytesprogress.New(10_000_000, func(total int64) {
		log.Printf("%d of %d MB", total/1_000_000, res.ContentLength/1_000_000)
	})

	if _, err := io.Copy(io.MultiWriter(f, progress), res.Body); err != nil {
		return err
	}

	log.Printf("done: %d bytes", progress.Total())

	return f.Close()
}
```
