![Laravel Go Fake Cartoons](banners/laravel-go-fake-cartoons.png)

# Laravel Go Fake Cartoons

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-fake-cartoons?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-fake-cartoons/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-fake-cartoons/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-fake-cartoons/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-fake-cartoons?style=flat-square)](LICENSE.md)

Cartoon company names for [Laravel for Go](https://go.laravel.com) model factories: Planet Express, Krusty Krab, ACME Corporation, Monsters, Inc. and friends.

Go port of [jeffersongoncalves/laravel-fake-cartoons](https://github.com/jeffersongoncalves/laravel-fake-cartoons). Go can't add methods to `factory.Faker`, so it's a function that takes the faker: it uses the faker's seeded randomness, so tests stay reproducible.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-fake-cartoons
```

## Usage

```go
import fakecartoons "github.com/jeffersongoncalves/laravel-go-fake-cartoons"

var Company = factory.New(func(fake *factory.Faker) models.Company {
	return models.Company{Name: fakecartoons.Company(fake)} // "Planet Express"
})
```

`fakecartoons.Companies` lists every name.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
