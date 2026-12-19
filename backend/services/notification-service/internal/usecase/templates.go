package usecase

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// templateFunc renders the subject and body for a notification template.
type templateFunc func(data map[string]any) (subject, body string)

var notificationTemplates = map[string]templateFunc{
	"order_confirmation": func(data map[string]any) (string, string) {
		return "Your Nexus Commerce order is confirmed",
			fmt.Sprintf("Order %s has been received. Total: $%s", stringField(data, "order_id"), formatCents(data["total_cents"]))
	},
	"order_status_changed": func(data map[string]any) (string, string) {
		return "Your order status changed",
			fmt.Sprintf("Order %s is now %s.", stringField(data, "order_id"), stringField(data, "status"))
	},
	"inventory_low": func(data map[string]any) (string, string) {
		return "Low stock alert",
			fmt.Sprintf("Product %s (%s) is low on stock: %s remaining.",
				stringField(data, "product_id"), stringField(data, "sku"), stringField(data, "stock"))
	},
}

func renderTemplate(name string, data map[string]any) (subject, body string, ok bool) {
	render, found := notificationTemplates[strings.TrimSpace(name)]
	if !found {
		return "", "", false
	}
	subject, body = render(data)
	return subject, body, true
}

func stringField(data map[string]any, key string) string {
	v, ok := data[key]
	if !ok || v == nil {
		return ""
	}
	switch n := v.(type) {
	case string:
		return n
	case json.Number:
		return n.String()
	default:
		return fmt.Sprint(n)
	}
}

func formatCents(v any) string {
	var cents int64
	switch n := v.(type) {
	case float64:
		cents = int64(n)
	case int64:
		cents = n
	case int:
		cents = int64(n)
	case int32:
		cents = int64(n)
	case json.Number:
		if parsed, err := n.Int64(); err == nil {
			cents = parsed
		} else if parsed, err := strconv.ParseFloat(n.String(), 64); err == nil {
			cents = int64(parsed)
		}
	case string:
		if parsed, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64); err == nil {
			cents = parsed
		}
	}
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}
