package delivery

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// RequestLogger adalah middleware yang mencatat setiap request memakai logrus.
// Ia menunggu handler selesai (c.Next), lalu menulis satu baris log berisi
// metode, alamat, kode status, lama proses, dan alamat IP pemanggil.
// Level log mengikuti status: 5xx = error, 4xx = warning, selain itu = info.
func RequestLogger(log *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		status := c.Writer.Status()
		entry := log.WithFields(logrus.Fields{
			"method":      c.Request.Method,
			"path":        c.Request.URL.Path,
			"status":      status,
			"duration_ms": time.Since(start).Milliseconds(),
			"client_ip":   c.ClientIP(),
		})

		switch {
		case status >= 500:
			entry.Error("request gagal di server")
		case status >= 400:
			entry.Warn("request ditolak")
		default:
			entry.Info("request selesai")
		}
	}
}
