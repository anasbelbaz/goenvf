# goenvf

Parse .env files and print resolved key/value pairs.

## Install

```sh
go install ./...
```

Or build a local binary:

```sh
go build -o goenvf .
```

## Usage

```sh
goenvf              # reads ./.env
goenvf prod.env
goenvf -export .env
```

## License

MIT
