# 🌍 nesttr/deepl-translator

[![Go Report Card](https://goreportcard.com/badge/github.com/nesttr/deepl-translator)](https://goreportcard.com/report/github.com/nesttr/deepl-translator)
[![MIT License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![DeepL API](https://img.shields.io/badge/API-DeepL-042d38)](https://www.deepl.com/docs-api)

**nesttr/deepl-translator** is a high-performance CLI utility designed to automate the translation of JSON files. By utilizing the DeepL API with a smart batching algorithm, it ensures cost-efficiency and data integrity.

## ✨ Key Features

- **⚡ Smart Batching (Chunking):** Groups keys into atomic batches of up to 2000 characters to minimize API requests.
- **🛡️ Pre-validation:** Locally validates 100+ target language variants before making API calls.
- **📊 Quota Safety:** Checks your DeepL usage limits in real-time before starting.
- **🚀 Zero Dependency:** Compiles into a single static binary. No need for Go/Python/Node.js on the target machine.

## 🛠 Installation

```bash
git clone [https://github.com/nesttr/deepl-translator.git](https://github.com/nesttr/deepl-translator.git)
cd deepl-translator
go mod init [github.com/nesttr/deepl-translator](https://github.com/nesttr/deepl-translator)
go mod tidy
make build