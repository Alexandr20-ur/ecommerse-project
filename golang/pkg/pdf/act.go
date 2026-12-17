package pdf

import (
	"bytes"
	"embed"
	"fmt"
	"io"

	"ecommerce/internal/vk/domain"

	"github.com/signintech/gopdf"
)

//go:embed fonts/DejaVuSans.ttf
var fontFS embed.FS

// ActDocument — данные для PDF акта.
type ActDocument struct {
	Act         domain.Act
	CarBrand    string
	CarModel    string
	LicensePlate string
	ReceiptJPEG []byte // optional
}

// GenerateActPDF строит PDF акта выполненных работ.
func GenerateActPDF(doc ActDocument) ([]byte, error) {
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	pdf.AddPage()

	fontBytes, err := fontFS.ReadFile("fonts/DejaVuSans.ttf")
	if err != nil {
		return nil, fmt.Errorf("pdf font: %w", err)
	}
	if err := pdf.AddTTFFontData("dejavu", fontBytes); err != nil {
		return nil, fmt.Errorf("pdf AddTTFFontData: %w", err)
	}
	if err := pdf.SetFont("dejavu", "", 14); err != nil {
		return nil, err
	}

	y := 30.0
	write := func(size float64, text string) error {
		if err := pdf.SetFont("dejavu", "", size); err != nil {
			return err
		}
		pdf.SetXY(40, y)
		if err := pdf.Cell(nil, text); err != nil {
			return err
		}
		y += size + 6
		return nil
	}

	if err := write(18, fmt.Sprintf("Акт выполненных работ №%s", doc.Act.ActNumber)); err != nil {
		return nil, err
	}
	y += 4
	_ = write(11, "Дата: "+doc.Act.ServiceDate.Format("02.01.2006"))
	_ = write(11, fmt.Sprintf("Авто: %s %s, %s", doc.CarBrand, doc.CarModel, doc.LicensePlate))
	_ = write(11, fmt.Sprintf("Сервис: «%s», г. %s", doc.Act.ServiceName, doc.Act.ServiceCity))
	y += 8

	_ = write(12, "Выполненные работы и запчасти:")
	y += 2

	for _, item := range doc.Act.Items {
		prefix := "Работа"
		if item.ItemType == domain.ActItemTypePart {
			prefix = "Запчасть"
		}
		line := fmt.Sprintf("• %s: %s — %.0f ₽", prefix, item.Name, item.Total)
		if item.ItemType == domain.ActItemTypePart && item.Quantity > 1 {
			line = fmt.Sprintf("• %s: %s ×%d — %.0f ₽", prefix, item.Name, item.Quantity, item.Total)
		}
		if err := write(10, line); err != nil {
			return nil, err
		}
	}

	y += 8
	_ = write(13, fmt.Sprintf("Итого: %.0f ₽", doc.Act.TotalAmount))
	_ = write(10, fmt.Sprintf("Гарантия на работы — %d месяцев.", doc.Act.WarrantyMonths))
	_ = write(10, "Акт сохранён в истории вашего авто.")

	if len(doc.ReceiptJPEG) > 0 {
		y += 10
		_ = write(11, "Чек:")
		imgHolder, err := gopdf.ImageHolderByBytes(doc.ReceiptJPEG)
		if err == nil {
			_ = pdf.ImageByHolder(imgHolder, 40, y, &gopdf.Rect{W: 120, H: 160})
		}
	}

	var buf bytes.Buffer
	if _, err := pdf.WriteTo(&buf); err != nil {
		return nil, fmt.Errorf("pdf write: %w", err)
	}
	return buf.Bytes(), nil
}

// GenerateActPDFReader — удобная обёртка io.Reader.
func GenerateActPDFReader(doc ActDocument) (io.Reader, int64, error) {
	b, err := GenerateActPDF(doc)
	if err != nil {
		return nil, 0, err
	}
	return bytes.NewReader(b), int64(len(b)), nil
}
