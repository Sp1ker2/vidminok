//go:build js

// Engine is the API without a server: the same answers, inside of a browser.
package main

import (
	"encoding/json"
	"net/url"
	"syscall/js"

	"vidminok/server/internal/api"
)

func main() {
	js.Global().Set("vidminok", js.FuncOf(func(_ js.Value, args []js.Value) any {
		u, err := url.Parse(args[1].String())
		if err != nil {
			return nil
		}
		a, ok := api.Serve(args[0].String(), u.Path, u.Query(), []byte(args[2].String()))
		if !ok {
			a = api.Fail(404, "not_found", "Тут немає сервера, тому й ключів немає")
		}
		b, _ := json.Marshal(a.Body)
		return map[string]any{"status": a.Status, "body": string(b)}
	}))
	select {}
}
