package main

import "github.com/gin-gonic/gin"

func main() {
  router := gin.Default()
  router.SetTrustedProxies(nil)
  router.GET("/", func(c *gin.Context) {
	//map
    c.JSON(200, gin.H{
      "message": "To do api is running.",
	  "status": "success",
    })
  })

  router.Run("localhost:8000") // listens on 0.0.0.0:8080 by default
}