# gomoralis

**gomoralis** is a lightweight and idiomatic Go SDK for integrating with the **Moralis Web3 Data API**.

It is designed for simplicity, correctness, and ease of integration in production systems.

[![Go Version](https://img.shields.io/badge/Go-%3E%3D%201.22-blue)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

## ✨ Features

- 🚀 **Simple & Idiomatic API**
  Clean, readable interfaces that follow Go best practices.

- 🧵 **Context Support**
  Full support for `context.Context` for cancellation and timeouts.

- 🪶 **Zero External Dependencies**
  Uses only the Go standard library.

## 📦 Installation

```bash
go get github.com/andyle182810/gomoralis
```

## 🚀 Quick Start

```go
client, err := gomoralis.NewClient(
    "YOUR_API_KEY",
    gomoralis.WithDebug(true),
)
if err != nil {
    log.Fatal(err)
}

resp, err := client.GetWalletNFTs(
    context.Background(),
    &gomoralis.GetWalletNFTsRequest{
        Address: "0xcB1C1FdE09f811B294172696404e88E658659905",
        Chain:   "eth",
        Format:  "decimal",
        Limit:   25,
    },
)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Found %d NFTs\n", len(resp.Result))
```

## 🧪 Testing

Required environment variables:

```bash
MORALIS_HOST=https://deep-index.moralis.io/api/v2.2
MORALIS_API_KEY=your_api_key
```

Run tests:

```bash
go test ./...
```

## 📬 Support

For bugs, questions, or feature requests:

- Open an issue on GitHub
  👉 [https://github.com/andyle182810/gomoralis/issues](https://github.com/andyle182810/gomoralis/issues)
- Email: **[andyle182810@gmail.com](mailto:andyle182810@gmail.com)**

## 📄 License

**gomoralis** is licensed under the **MIT License**.
See the [LICENSE](LICENSE) file for details.
