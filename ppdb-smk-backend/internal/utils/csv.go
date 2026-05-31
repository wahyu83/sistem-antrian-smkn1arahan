package utils

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func ExportLaporanCSV(c *gin.Context, rekap, detail []map[string]interface{}) {
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=laporan-pendaftar-%s.csv", time.Now().Format("20060102")))

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	writer.Write([]string{"REKAP JUMLAH PENDAFTAR"})
	writer.Write([]string{"Kompetensi", "Total", "Menunggu", "Dipanggil", "Diproses", "Selesai", "Skip"})

	totalT := 0
	totalW := 0
	totalC := 0
	totalP := 0
	totalD := 0
	totalS := 0
	for _, row := range rekap {
		t := toInt(row["total"])
		w := toInt(row["waiting"])
		cnt := toInt(row["called"])
		p := toInt(row["processing"])
		d := toInt(row["done"])
		s := toInt(row["skip"])
		totalT += t
		totalW += w
		totalC += cnt
		totalP += p
		totalD += d
		totalS += s
		writer.Write([]string{
			fmt.Sprintf("%v", row["kompetensi_nama"]),
			itoa(t), itoa(w), itoa(cnt), itoa(p), itoa(d), itoa(s),
		})
	}
	writer.Write([]string{"TOTAL", itoa(totalT), itoa(totalW), itoa(totalC), itoa(totalP), itoa(totalD), itoa(totalS)})
	writer.Write([]string{""})

	writer.Write([]string{"DETAIL PENDAFTAR"})
	writer.Write([]string{"No. Antrian", "Nama Pendaftar", "NISN", "Asal Sekolah", "Kompetensi", "Status",
		"IJZ", "KK", "AKT", "KIP", "FTO", "RPT", "SPJ"})

	statusLabel := map[string]string{
		"waiting":    "Menunggu",
		"called":     "Dipanggil",
		"processing": "Diproses",
		"done":       "Selesai",
		"skip":       "Dilewati",
	}

	ceklis := func(v interface{}) string {
		b, ok := v.(bool)
		if ok && b {
			return "Ya"
		}
		return "Tidak"
	}

	for _, row := range detail {
		status := fmt.Sprintf("%v", row["status"])
		label := status
		if l, ok := statusLabel[status]; ok {
			label = l
		}
		writer.Write([]string{
			fmt.Sprintf("'%v", row["nomor_antrian"]),
			fmt.Sprintf("%v", row["nama_lengkap"]),
			fmt.Sprintf("'%v", row["nisn"]),
			fmt.Sprintf("%v", row["asal_sekolah"]),
			fmt.Sprintf("%v", row["kompetensi_nama"]),
			label,
			ceklis(row["berkas_ijazah"]),
			ceklis(row["berkas_kk"]),
			ceklis(row["berkas_akta"]),
			ceklis(row["berkas_kip"]),
			ceklis(row["berkas_foto"]),
			ceklis(row["berkas_rapot"]),
			ceklis(row["berkas_spjtm"]),
		})
	}

	c.Status(http.StatusOK)
}

func toInt(v interface{}) int {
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

func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}

func ExportCSV(c *gin.Context, data []map[string]interface{}) {
	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=laporan-ppdb-%s.csv", time.Now().Format("20060102")))

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	writer.Write([]string{"Kompetensi", "Total", "Selesai", "Menunggu", "Skip"})

	for _, row := range data {
		writer.Write([]string{
			fmt.Sprintf("%v", row["kompetensi_nama"]),
			fmt.Sprintf("%v", row["total"]),
			fmt.Sprintf("%v", row["selesai"]),
			fmt.Sprintf("%v", row["menunggu"]),
			fmt.Sprintf("%v", row["skip"]),
		})
	}

	c.Status(http.StatusOK)
}
