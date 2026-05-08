# Cache

Simple cache implementation for Udemy course [GOLANG NINJA - Разработка Веб-Приложений на Go](https://semrush.udemy.com/course/golang-ninja/)

## Installation

```shell
go get github.com/therenotomorrow/cache@latest
```

## Usage

See also [example_test.go](example_test.go)

```go
package main

import (
	"fmt"

	"github.com/therenotomorrow/cache"
)

func main() {
	cache := cache.New()

	cache.Set("userId", 42)
	userId := cache.Get("userId")

	fmt.Println(userId)

	cache.Delete("userId")
	userId = cache.Get("userId")

	fmt.Println(userId)
}
```

## Development

### System Requirements

```shell
go version
# go version go1.26

just --version
# just 1.42
```

### Download sources

```shell
PROJECT_ROOT=cache
git clone https://github.com/therenotomorrow/cache.git "$PROJECT_ROOT"
cd "$PROJECT_ROOT"
```

### Setup dependencies

```shell
# install dependencies
just install

# check code integrity
just code test
```

## Testing

```shell
# run quick checks
just test smoke # or just test

# run with coverage
just test cover
```

## License

This project is licensed under the terms of the [MIT license](./LICENSE).
