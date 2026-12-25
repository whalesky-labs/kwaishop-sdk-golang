// This example uses a local gateway. Real applications can omit WithBaseURL.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"time"

	kwaishop "github.com/whalesky-labs/kwaishop-sdk-golang"
	"github.com/whalesky-labs/kwaishop-sdk-golang/services/order"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /open/order/detail", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("param") != `{"oid":202110987654321}` || r.FormValue("sign") == "" {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"result":1,"data":{"orderBaseInfo":{"oid":"202110987654321","sellerNick":"示例店铺"}}}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := kwaishop.NewClient("demo-app", "demo-secret", "demo-sign", kwaishop.WithBaseURL(server.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result, err := client.Order.Detail(ctx, "demo-token", &order.DetailParams{Oid: 202110987654321})
	if err != nil {
		log.Fatal(err)
	}
	if result.Data == nil || result.Data.OrderBaseInfo == nil {
		log.Fatal("missing order information")
	}
	info := result.Data.OrderBaseInfo
	fmt.Printf("店铺 %s，订单 %s\n", info.SellerNick, info.Oid)
}
