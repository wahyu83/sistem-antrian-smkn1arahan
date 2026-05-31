package utils

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jung-kurt/gofpdf"
)

func ExportLaporanPDF(c *gin.Context, rekap, detail []map[string]interface{}, tanggalMulai, tanggalSelesai string) {
	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(8, 10, 8)
	pdf.AddPage()

	pdf.SetFont("Helvetica", "B", 14)
	pdf.CellFormat(0, 8, "LAPORAN PENDAFTAR", "", 1, "C", false, 0, "")
	pdf.SetFont("Helvetica", "", 9)

	periode := "Semua Tanggal"
	if tanggalMulai != "" && tanggalSelesai != "" {
		periode = fmt.Sprintf("Periode: %s s/d %s", tanggalMulai, tanggalSelesai)
	} else if tanggalMulai != "" {
		periode = fmt.Sprintf("Dari: %s", tanggalMulai)
	} else if tanggalSelesai != "" {
		periode = fmt.Sprintf("Sampai: %s", tanggalSelesai)
	}
	pdf.CellFormat(0, 6, periode, "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, fmt.Sprintf("Dicetak: %s", time.Now().Format("02-01-2006 15:04")), "", 1, "C", false, 0, "")
	pdf.Ln(4)

	pdf.SetFont("Helvetica", "B", 9)
	pdf.CellFormat(0, 6, "REKAP JUMLAH PENDAFTAR", "", 1, "L", false, 0, "")
	pdf.Ln(1)

	rekColWidths := []float64{55, 18, 23, 23, 23, 23, 18}
	rekHeaders := []string{"Kompetensi", "Total", "Waiting", "Called", "Process", "Done", "Skip"}

	pdf.SetFont("Helvetica", "B", 7)
	pdf.SetFillColor(230, 230, 230)
	for i, h := range rekHeaders {
		pdf.CellFormat(rekColWidths[i], 6, h, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	tTotal, tWait, tCall, tProc, tDone, tSkip := 0, 0, 0, 0, 0, 0
	pdf.SetFont("Helvetica", "", 7)
	for _, row := range rekap {
		tt := toIntP(row["total"])
		tw := toIntP(row["waiting"])
		tc := toIntP(row["called"])
		tp := toIntP(row["processing"])
		td := toIntP(row["done"])
		ts := toIntP(row["skip"])
		tTotal += tt; tWait += tw; tCall += tc; tProc += tp; tDone += td; tSkip += ts

		vals := []string{
			truncate(fmt.Sprintf("%v", row["kompetensi_nama"]), 30),
			fmt.Sprintf("%d", tt), fmt.Sprintf("%d", tw), fmt.Sprintf("%d", tc),
			fmt.Sprintf("%d", tp), fmt.Sprintf("%d", td), fmt.Sprintf("%d", ts),
		}
		for i, v := range vals {
			align := "L"
			if i > 0 {
				align = "C"
			}
			pdf.CellFormat(rekColWidths[i], 5, v, "1", 0, align, false, 0, "")
		}
		pdf.Ln(-1)
	}

	pdf.SetFont("Helvetica", "B", 7)
	pdf.SetFillColor(240, 240, 240)
	totVals := []string{"TOTAL", fmt.Sprintf("%d", tTotal), fmt.Sprintf("%d", tWait), fmt.Sprintf("%d", tCall),
		fmt.Sprintf("%d", tProc), fmt.Sprintf("%d", tDone), fmt.Sprintf("%d", tSkip)}
	for i, v := range totVals {
		align := "L"
		if i > 0 {
			align = "C"
		}
		pdf.CellFormat(rekColWidths[i], 5, v, "1", 0, align, true, 0, "")
	}
	pdf.Ln(-1)
	pdf.Ln(4)

	pdf.SetFont("Helvetica", "B", 9)
	pdf.CellFormat(0, 6, "DETAIL PENDAFTAR", "", 1, "L", false, 0, "")
	pdf.Ln(1)

	colWidths := []float64{24, 37, 25, 32, 22, 22, 10, 10, 10, 10, 10, 10, 10}
	headers := []string{"No. Antrian", "Nama", "NISN", "Asal Sekolah", "Kompetensi", "Status",
		"IJZ", "KK", "AKT", "KIP", "FTO", "RPT", "SPJ"}

	pdf.SetFont("Helvetica", "B", 7)
	pdf.SetFillColor(230, 230, 230)
	for i, h := range headers {
		pdf.CellFormat(colWidths[i], 6, h, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	statusLabel := map[string]string{
		"waiting": "Menunggu", "called": "Dipanggil", "processing": "Diproses",
		"done": "Selesai", "skip": "Dilewati",
	}

	pdf.SetFont("Helvetica", "", 7)
	for _, row := range detail {
		rowData := []string{
			fmt.Sprintf("%v", row["nomor_antrian"]),
			truncate(fmt.Sprintf("%v", row["nama_lengkap"]), 18),
			fmt.Sprintf("%v", row["nisn"]),
			truncate(fmt.Sprintf("%v", row["asal_sekolah"]), 16),
			fmt.Sprintf("%v", row["kompetensi_kode"]),
			statusLabel[fmt.Sprintf("%v", row["status"])],
			ceklisBool(row["berkas_ijazah"]),
			ceklisBool(row["berkas_kk"]),
			ceklisBool(row["berkas_akta"]),
			ceklisBool(row["berkas_kip"]),
			ceklisBool(row["berkas_foto"]),
			ceklisBool(row["berkas_rapot"]),
			ceklisBool(row["berkas_spjtm"]),
		}
		for i, v := range rowData {
			align := "L"
			if i >= 6 {
				align = "C"
			}
			pdf.CellFormat(colWidths[i], 5, v, "1", 0, align, false, 0, "")
		}
		pdf.Ln(-1)
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=laporan-pendaftar-%s.pdf", time.Now().Format("20060102")))
	pdf.Output(c.Writer)
	c.Status(http.StatusOK)
}

func toIntP(v interface{}) int {
	switch val := v.(type) {
	case int64:
		return int(val)
	case float64:
		return int(val)
	case int:
		return val
	}
	return 0
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) > n {
		return string(runes[:n-1]) + "\u2026"
	}
	return s
}

func ceklisBool(v interface{}) string {
	b, ok := v.(bool)
	if ok && b {
		return "Y"
	}
	return "-"
}
