package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/Knetic/govaluate"
)

func main() {
	r := gin.Default()
	r.SetTrustedProxies(nil)
	r.LoadHTMLGlob("templates/*")

	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "kalkulator.html", nil)
	})

	r.POST("/hitung", func(c *gin.Context) {
		ekspresi := c.PostForm("ekspresi")

		expression, err := govaluate.NewEvaluableExpression(ekspresi)
		if err != nil {
			c.HTML(http.StatusOK, "kalkulator.html", gin.H{
				"Hasil":    "Error",
				"Ekspresi": ekspresi,
			})
			return
		}

		hasil, err := expression.Evaluate(nil)
		if err != nil {
			c.HTML(http.StatusOK, "kalkulator.html", gin.H{
				"Hasil":    "Error",
				"Ekspresi": ekspresi,
			})
			return
		}

		c.HTML(http.StatusOK, "kalkulator.html", gin.H{
			"Hasil":    hasil,
			"Ekspresi": ekspresi,
		})
	})

	r.Run(":8080")
}