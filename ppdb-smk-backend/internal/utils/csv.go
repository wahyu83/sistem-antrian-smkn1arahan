package utils

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func ExportLaporanCSV(c *gin.Context, data []map[string]interface{}) {
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=laporan-ppdb-%s.csv", time.Now().Format("20060102")))

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	writer.Write([]string{"No. Antrian", "Nama Pendaftar", "NISN", "Asal Sekolah", "Kompetensi", "Status"})

	statusLabel := map[string]string{
		"waiting":    "Menunggu",
		"called":     "Dipanggil",
		"processing": "Diproses",
		"done":       "Selesai",
		"skip":       "Dilewati",
	}

	for _, row := range data {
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
		})
	}

	c.Status(http.StatusOK)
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
