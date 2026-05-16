package slack

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

const maxTimestampAge = 5 * time.Minute

func VerifySignatureMiddleware(signingSecret string) gin.HandlerFunc {
	if signingSecret == "" {
		log.Println("WARNING: SLACK_SIGNING_SECRET is empty, signature verification will always fail")
	} else {
		log.Printf("Slack signature middleware loaded (secret length: %d)", len(signingSecret))
	}

	return func(c *gin.Context) {
		timestamp := c.GetHeader("X-Slack-Request-Timestamp")
		signature := c.GetHeader("X-Slack-Signature")

		if timestamp == "" || signature == "" {
			log.Printf("slack auth failed: missing headers (timestamp=%q, sig=%q)", timestamp, signature)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		ts, err := strconv.ParseInt(timestamp, 10, 64)
		if err != nil {
			log.Printf("slack auth failed: invalid timestamp %q", timestamp)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		age := time.Since(time.Unix(ts, 0))
		if age > maxTimestampAge {
			log.Printf("slack auth failed: timestamp too old (%v)", age)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

		baseString := fmt.Sprintf("v0:%s:%s", timestamp, string(body))
		mac := hmac.New(sha256.New, []byte(signingSecret))
		mac.Write([]byte(baseString))
		expected := "v0=" + hex.EncodeToString(mac.Sum(nil))

		if !hmac.Equal([]byte(expected), []byte(signature)) {
			log.Printf("slack auth failed: signature mismatch (got=%s)", signature[:20]+"...")
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		c.Next()
	}
}
