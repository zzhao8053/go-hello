# hello

just say hello

## Install

import code

```bash
go get github.com/zzhao8053/go-hello@latest
```

install cmd

```bash
go install github.com/zzhao8053/go-hello/cmd/hello@latest
```

## Example

Here's a simple example as follows:

```go
package main

import (
  "fmt"
  "github.com/zzhao8053/go-hello"
)

func main() {
  result := hello.Hello("Frank")
  fmt.Println(result)
}
```