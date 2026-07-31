# cpf-cnpj-validator

![License](https://img.shields.io/github/license/lluanaa/cpf-cnpj-validator)
![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)
![Tests](https://img.shields.io/badge/tests-passing-brightgreen)

A Go package for validating Brazilian CPF and CNPJ documents, including the new **alphanumeric** CNPJ format defined by [Nota Técnica Conjunta COCAD/SUARA/RFB nº 49/2024](https://www.gov.br/receitafederal/pt-br/acesso-a-informacao/acoes-e-programas/programas-e-atividades/cnpj-alfanumerico).

## Why

Starting July 2026, the Brazilian Federal Revenue (Receita Federal) will start issuing CNPJs with letters in the first 12 positions, keeping the last 2 check digits numeric. This package supports both the legacy numeric format and the new alphanumeric format - with zero external dependencies.

## Installation

```bash
go get github.com/lluanaa/cpf-cnpj-validator
```

## Usage

### CNPJ

```go
import "github.com/lluanaa/cpf-cnpj-validator/cnpj"

cnpj.Validate("11.222.333/0001-81")   // true  (legacy numeric format)
cnpj.Validate("12.ABC.345/01DE-35")   // true  (alphanumeric format)
cnpj.Validate("00.000.000/0000-00")   // false (all-zero CNPJ)

cnpj.IsNumeric("11222333000181")      // true
cnpj.IsAlphanumeric("12ABC34501DE35") // true

cnpj.Clean("11.222.333/0001-81")      // "11222333000181"
```

### CPF

```go
import "github.com/lluanaa/cpf-cnpj-validator/cpf"

cpf.Validate("529.982.247-25")  // true
cpf.Validate("111.111.111-11")  // false (all digits equal)

cpf.Clean("529.982.247-25")     // "52998224725"
```

## How it works

Both documents use check digits calculated via modulo 11:

1. Each character in the base has a numeric value (`'0'`-`'9'` → 0-9, `'A'`-`'Z'` → 17-42, i.e. ASCII code minus 48)
2. Each position has a fixed weight
3. Multiply value × weight, sum everything, then take the remainder of the division by 11
4. If the remainder is less than 2, the check digit is 0; otherwise, `11 - remainder`

The second check digit repeats the process, including the first check digit in the base.

## Tests

```bash
go test ./... -v
```
