package mt5

import (
	"fmt"
	pb "github.com/MetaRPC/GoMT5/package"
)

// Inspect the generated response without opening a terminal.
func ExampleMT5Account_OpenedOrders() {
	data := &pb.OpenedOrdersData{
		OpenedOrders:  []*pb.OpenedOrderInfo{},
		PositionInfos: []*pb.PositionInfo{{}, {}},
	}
	fmt.Println("Pending orders", len(data.GetOpenedOrders()))
	fmt.Println("Positions", len(data.GetPositionInfos()))
	// Output:
	// Pending orders 0
	// Positions 2
}
