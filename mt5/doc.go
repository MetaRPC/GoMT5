// Package mt5 provides the MetaRPC Go client for the MetaTrader 5 (MT5) gRPC API.
//
// Use [MT5Account] for the RPC methods, [MT5Service] for higher-level reads
// and [MT5Sugar] for convenience methods. Start with a demo account and keep
// credentials on your server. Opening a hosted terminal can incur usage fees.
//
// # Reading open orders
//
// Pass a context and a non-nil OpenedOrdersRequest to [MT5Account.OpenedOrders].
// Check its error before reading GetOpenedOrders for pending orders and
// GetPositionInfos for positions. One collection may be empty while the
// other contains records.
//
// The example for [MT5Account.OpenedOrders] uses an in-memory reply. It
// requires no broker login, does not open a terminal and sends no orders.
//
// See the [Go SDK guide] for connection setup and the [migration lab] for
// six related REST response comparisons in 16 languages.
//
// [Go SDK guide]: https://metarpc.github.io/GoMT5/
// [migration lab]: https://github.com/MetaRPC/MetaRPC/tree/main/migration
package mt5
