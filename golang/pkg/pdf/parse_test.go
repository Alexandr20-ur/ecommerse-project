package pdf

import (
	"ecommerce/internal/vk/domain"
	"testing"
	"time"
)

func TestParseWorkLine(t *testing.T) {
	item, err := ParseWorkLine("Замена колодок | 3200")
	if err != nil {
		t.Fatal(err)
	}
	if item.Name != "Замена колодок" || item.Price != 3200 || item.ItemType != domain.ActItemTypeWork {
		t.Fatalf("%+v", item)
	}
}

func TestParseWorkLines_Bulk(t *testing.T) {
	raw := "Замена колодок | 3200\nДиагностика ходовой | 1500\nЗамена масла в заднем редукторе | 900"
	items, err := ParseWorkLines(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("len=%d", len(items))
	}
	if items[2].Name != "Замена масла в заднем редукторе" || items[2].Price != 900 {
		t.Fatalf("%+v", items[2])
	}
}

func TestParsePartLine(t *testing.T) {
	item, err := ParsePartLine("Колодки | 4700 | 2")
	if err != nil {
		t.Fatal(err)
	}
	if item.Quantity != 2 || item.LineTotal() != 9400 {
		t.Fatalf("%+v total=%v", item, item.LineTotal())
	}
}

func TestSumDraftItems(t *testing.T) {
	sum := domain.SumDraftItems([]domain.DraftItem{
		{Price: 100, Quantity: 1},
		{Price: 50, Quantity: 2},
	})
	if sum != 200 {
		t.Fatalf("sum=%v", sum)
	}
}

func TestGenerateActPDF_Smoke(t *testing.T) {
	doc := ActDocument{
		Act: domain.Act{
			ActNumber:      "А-2026-1",
			ServiceDate:    time.Date(2026, 2, 20, 0, 0, 0, 0, time.Local),
			ServiceName:    "АвтоМастер",
			ServiceCity:    "Ижевск",
			TotalAmount:    9400,
			WarrantyMonths: 6,
			Items: []domain.ActItem{
				{ItemType: domain.ActItemTypeWork, Name: "Замена колодок", Price: 3200, Quantity: 1, Total: 3200},
				{ItemType: domain.ActItemTypePart, Name: "Колодки", Price: 4700, Quantity: 1, Total: 4700},
			},
		},
		CarBrand:     "Toyota",
		CarModel:     "Camry",
		LicensePlate: "A123BC18",
	}
	b, err := GenerateActPDF(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < 100 {
		t.Fatalf("pdf too small: %d", len(b))
	}
	if string(b[:4]) != "%PDF" {
		t.Fatalf("not a pdf: %q", string(b[:4]))
	}
}
