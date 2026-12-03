package esops

import "testing"

func TestParseSearchResponseES8(t *testing.T) {
	raw := []byte(`{
		"took": 5,
		"hits": {
			"total": {"value": 42, "relation": "eq"},
			"hits": [
				{"_index": "orders", "_id": "101", "_score": 1.5, "_source": {"amount": 99, "status": "paid"}}
			]
		}
	}`)
	res, err := parseSearchResponse(raw)
	if err != nil {
		t.Fatalf("parseSearchResponse failed: %v", err)
	}
	if res.Total != 42 || res.TookMs != 5 || len(res.Hits) != 1 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if res.Hits[0].ID != "101" || res.Hits[0].Index != "orders" {
		t.Fatalf("unexpected hit: %+v", res.Hits[0])
	}
}

func TestParseSearchResponseES6(t *testing.T) {
	raw := []byte(`{
		"took": 3,
		"hits": {
			"total": 12,
			"hits": []
		}
	}`)
	res, err := parseSearchResponse(raw)
	if err != nil {
		t.Fatalf("parseSearchResponse ES6 failed: %v", err)
	}
	if res.Total != 12 {
		t.Fatalf("expected total 12, got %d", res.Total)
	}
}
