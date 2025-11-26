package handlers

import (
	"io/ioutil"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MetricsHandler struct {
	PromURL string
}

func NewMetricsHandler(promUrl string) *MetricsHandler {
	return &MetricsHandler{PromURL: promUrl}
}

func (h *MetricsHandler) Query(c *gin.Context) {
	q := c.Query("q")
	resp, err := http.Get(h.PromURL + "/api/v1/query?query=" + q)
	if err != nil {
		c.JSON(500, gin.H{"error": "query failed"})
		return
	}
	b, _ := ioutil.ReadAll(resp.Body)
	c.Data(200, "application/json", b)
}
