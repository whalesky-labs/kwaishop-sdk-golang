package kwaishop_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	kwaishop "github.com/whalesky-labs/kwaishop-sdk-golang"
	"github.com/whalesky-labs/kwaishop-sdk-golang/internal/signature"
	"github.com/whalesky-labs/kwaishop-sdk-golang/services/distribution"
	"github.com/whalesky-labs/kwaishop-sdk-golang/services/item"
	"github.com/whalesky-labs/kwaishop-sdk-golang/services/order"
	"github.com/whalesky-labs/kwaishop-sdk-golang/spi"
)

// These vectors were computed with SignUtils in Java SDK 1.0.7725.
func TestJavaSignatures(t *testing.T) {
	fields := map[string]string{"appkey": "ks123", "method": "open.xxx.xxx", "access_token": "xxxx", "timestamp": "1583271919000", "version": "1"}
	for _, tc := range []struct{ param, md5, sha string }{
		{"{}", "861f425e3af77ab586f768206c306947", "YKN4xiWf8YCEPgOVuT4E18hZ0v5t5hqDJpMfqzMapSE="},
		{`{"title":"短袖", "relItemId":123456, "categoryId":12}`, "807d1364a6ad9cacd944cea4098dc59b", "A8l+B5hmnDUShCjxsFunSSP1ZSFm1CEZSiFdqXn73VM="},
		{`{"text":"a+b & c/大"}`, "11cc0f8f3776c48ff9da9a9fa7fa7a88", "+zhdDNmM0h18ApWc7Vl67STC3CWwiRU4BnnydcMcr9I="},
	} {
		fields["param"] = tc.param
		for method, expected := range map[string]string{kwaishop.MD5: tc.md5, kwaishop.HMACSHA256: tc.sha} {
			fields["signMethod"] = method
			got, err := signature.Sign(fields, "xxxxxx")
			if err != nil || got != expected {
				t.Fatalf("%s: %q %v", method, got, err)
			}
			values := url.Values{"sign": {got}}
			for k, v := range fields {
				values.Set(k, v)
			}
			var dst map[string]any
			if err = spi.Decode(values, "xxxxxx", method, &dst); err != nil {
				t.Fatal(err)
			}
			values.Set("param", "changed")
			if !errors.Is(spi.Verify(values, "xxxxxx", method), spi.ErrSignature) {
				t.Fatal("accepted altered payload")
			}
		}
	}
}

func TestConcurrentShops(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			return
		}
		fields := map[string]string{}
		for key := range r.Form {
			fields[key] = r.Form.Get(key)
		}
		sign, err := signature.Sign(fields, "sign")
		if err != nil || sign != fields["sign"] || len(fields) != 8 || len(fields["timestamp"]) != 13 || fields["signMethod"] != kwaishop.HMACSHA256 {
			t.Error("signature mismatch")
		}
		switch fields["method"] {
		case "open.order.detail":
			if fields["param"] != `{"oid":42}` {
				t.Error(fields["param"])
			}
			fmt.Fprintf(w, `{"result":1,"data":{"orderBaseInfo":{"oid":123456789012345678901234,"sellerOpenId":%q}}}`, fields["access_token"])
		case "open.shop.info.get":
			if fields["param"] != "{}" {
				t.Error(fields["param"])
			}
			io.WriteString(w, `{"result":1}`)
		case "open.order.address.update":
			if !strings.Contains(fields["param"], `"isPartialUpdate":false`) || len(r.URL.Query()) != 0 {
				t.Error("lost false flag or invalid URL")
			}
			io.WriteString(w, `{"result":1}`)
		default:
			t.Error(fields["method"])
		}
	}))
	defer server.Close()
	c := kwaishop.NewClient("app", "secret", "sign", kwaishop.WithBaseURL(server.URL))
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			token := fmt.Sprintf("店铺+%d&", i)
			res, err := c.Order.Detail(ctx, token, &order.DetailParams{Oid: 42})
			if err != nil {
				t.Error(err)
				return
			}
			info := res.Data.OrderBaseInfo
			if info.Oid != "123456789012345678901234" || string(info.SellerOpenID) != token {
				t.Error("id or shop mismatch")
			}
		}()
	}
	wg.Wait()
	if _, err := c.Shop.InfoGet(ctx, "token", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Order.AddressUpdate(ctx, "token", &order.AddressUpdateParams{OrderID: 42, IsPartialUpdate: kwaishop.Ptr(false)}); err != nil {
		t.Fatal(err)
	}
}

func TestOAuth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("app_id") != "app" || r.FormValue("app_secret") != "secret" {
			t.Error("application credentials")
		}
		switch r.FormValue("grant_type") {
		case "refresh_token":
			if r.Method != "POST" || r.URL.Path != "/oauth2/refresh_token" || r.PostFormValue("refresh_token") != "old" || r.URL.RawQuery != "" {
				t.Error("refresh grant")
			}
		case "code", "client_credentials":
			if r.Method != "GET" || r.URL.Path != "/oauth2/access_token" || r.FormValue("grant_type") == "code" && r.FormValue("code") != "a+b" {
				t.Error("access grant")
			}
		default:
			t.Error("grant")
		}
		io.WriteString(w, `{"result":1,"access_token":"new","refresh_token":"rotated","scopes":"a,b","expires_in":60}`)
	}))
	defer server.Close()
	a := kwaishop.NewClient("app", "secret", "", kwaishop.WithBaseURL(server.URL)).Auth
	ctx := context.Background()
	u, err := url.Parse(a.AuthorizeURL("https://example.org/?a=1&b=2", []string{"a", "b"}, "x+y"))
	if err != nil || u.Query().Get("state") != "x+y" || u.Query().Get("scope") != "a,b" {
		t.Fatal(err)
	}
	token, err := a.Exchange(ctx, "a+b")
	if err != nil || len(token.Scopes) != 2 {
		t.Fatal(err)
	}
	token, err = a.Refresh(ctx, "old")
	if err != nil || token.RefreshToken != "rotated" {
		t.Fatal(err)
	}
	if _, err = a.ClientCredentials(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestGatewayErrors(t *testing.T) {
	var apiErr *kwaishop.APIError
	var httpErr *kwaishop.HTTPError
	var decodeErr *kwaishop.DecodeError
	for _, tc := range []struct {
		status int
		body   string
		target any
	}{
		{200, `{"result":15,"sub_code":123,"error_msg":"busy"}`, &apiErr},
		{403, `{"result":24,"code":"auth"}`, &apiErr},
		{503, "html", &httpErr}, {200, `{}`, &decodeErr}, {200, `{"result":1,"data":false}`, &decodeErr},
	} {
		c := kwaishop.NewClient("app", "", "sign", kwaishop.WithHTTPClient(&http.Client{Transport: roundTrip(func(*http.Request) (*http.Response, error) { return response(tc.status, tc.body), nil })}))
		_, err := c.Shop.InfoGet(context.Background(), "token", nil)
		if !errors.As(err, tc.target) {
			t.Fatalf("%s: %v", tc.body, err)
		}
		if tc.status == 200 && tc.target == &apiErr && (!apiErr.RateLimited() || apiErr.SubCode != "123") {
			t.Fatal(apiErr)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := kwaishop.NewClient("app", "secret", "sign", kwaishop.WithBaseURL("http://127.0.0.1"))
	_, err := c.Raw(ctx, "GET", "open.order.detail", "private-token", nil)
	if !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "private-token") {
		t.Fatal(err)
	}
}

func TestResponseVariants(t *testing.T) {
	for _, data := range []string{`{"data":{"qualificationId":12}}`, `{"data":[{"qualificationId":"12"}]}`} {
		var result item.QualificationCollectionConfigResult
		if err := json.Unmarshal([]byte(data), &result); err != nil || len(result.Data) != 1 || result.Data[0].QualificationID != "12" {
			t.Fatal(err)
		}
	}
	for _, data := range []string{`[{"goodsId":12}]`, `{"itemList":[{"goodsId":"12"}]}`} {
		var page distribution.BrandItemList
		if err := json.Unmarshal([]byte(data), &page); err != nil || len(page.ItemList) != 1 || page.ItemList[0].GoodsID != "12" {
			t.Fatal(err)
		}
	}
}
