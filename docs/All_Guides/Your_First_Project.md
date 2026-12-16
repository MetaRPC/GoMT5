# Your First Project in 10 Minutes (Go)

> **Hands-on Quick Start** - Create a working trading project with MetaTrader 5 and GoMT5 from scratch.

---

## Step 0: Obtain Your API Key

To connect to MetaRPC endpoints (`mt5.mrpc.pro:443`), obtain your API key:
1. Register for free at [https://mrpc.pro/signup](https://mrpc.pro/signup?lang=en&utm_source=github&utm_medium=referral&utm_campaign=sdk_docs_signup&utm_content=gomt5_en).
2. Generate your API token in your dashboard at [https://mrpc.pro/my](https://mrpc.pro/my).
3. Set your token in your environment or connection config.

---

## Step 1: Create Your Project

Create a new directory for your trading bot:

```bash
mkdir my_gomt5_bot
cd my_gomt5_bot
go mod init my_gomt5_bot
```

Install the account client and its generated message types.

```bash
go get github.com/MetaRPC/GoMT5/mt5@latest
```

---

### Check the reply before connecting

The [offline example](https://github.com/MetaRPC/GoMT5/blob/main/mt5/example_orders_test.go) shows how two positions can coexist with zero pending orders. [Compare MT4 and MT5 response fields in 16 languages](https://github.com/MetaRPC/MetaRPC/tree/main/migration).

## Step 2: Read a demo account summary

Opening a hosted terminal can incur fees. This example reads the account and attempts to disconnect on return. It does not submit orders.

Create `main.go`:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	mt5 "github.com/MetaRPC/GoMT5/mt5"
	pb "github.com/MetaRPC/GoMT5/package"
	"github.com/google/uuid"
)

func main() {
	if err := readSummary(); err != nil {
		log.Fatal(err)
	}
}

func readSummary() (result error) {
	login, err := strconv.ParseUint(os.Getenv("MT5_LOGIN"), 10, 64)
	if err != nil || login == 0 {
		return fmt.Errorf("set MT5_LOGIN to the demo account number")
	}
	password, server := os.Getenv("MT5_PASSWORD"), os.Getenv("MT5_SERVER")
	if password == "" || server == "" || os.Getenv("MRPC_API_KEY") == "" {
		return fmt.Errorf("set MT5_PASSWORD, MT5_SERVER and MRPC_API_KEY")
	}
	account, err := mt5.NewMT5Account(login, password, "mt5.mrpc.pro:443", uuid.Nil)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := account.DisconnectAndClose(); closeErr != nil {
			result = errors.Join(result, fmt.Errorf("check the terminal in your panel: %w", closeErr))
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	timeout := uint32(120)
	if _, err := account.ConnectEx(ctx, &pb.ConnectExRequest{
		User: login, Password: password, MtClusterName: server, TimeoutSeconds: &timeout,
	}); err != nil {
		return err
	}
	summary, err := account.AccountSummary(ctx, &pb.AccountSummaryRequest{})
	if err != nil {
		return err
	}
	if summary == nil {
		return fmt.Errorf("missing account summary")
	}
	fmt.Printf("Balance: %.2f, Equity: %.2f %s\n", summary.AccountBalance, summary.AccountEquity, summary.AccountCurrency)
	return nil
}
```

The program uses the SDK's `MT5Account` helper (`github.com/MetaRPC/GoMT5/mt5`), which connects, keeps the terminal id and sends it
with your API key on every call.

---

## Step 3: Run the Program

Load `MRPC_API_KEY`, `MT5_LOGIN`, `MT5_PASSWORD` and `MT5_SERVER` into the environment from a secure source. Use the broker server name shown in the demo terminal. Do not commit credentials.

```bash
go mod tidy
go build .
go run .
```

```
Balance: 10000.00, Equity: 10000.00 USD
```

---

## 🚀 Next Steps

Congratulations! You have successfully established a direct gRPC connection to MetaTrader 5. Next:
- Explore **[gRPC Streaming](GRPC_STREAM_MANAGEMENT.md)** to listen to live ticks.
- Check the **[API Reference](../API_Reference/MT5Account.md)** for all 40+ available terminal methods.
- Learn about high-level risk management and auto-normalization in **[MT5Sugar](../API_Reference/MT5Sugar.md)**.
