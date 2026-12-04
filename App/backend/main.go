package main
import (
    "github.com/gin-gonic/gin"
    "net/http"
)
func main() {
    r := gin.Default()
    // Ruta para servir archivos estáticos
    r.Static("/static", "./static")

    // Ruta para la página principal
    r.GET("/", func(c *gin.Context) {
        c.File("./static/index.html")
    })
    // Ruta de ejemplo con JSON
    r.GET("/ping", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "message": "pong",
        })
    })

    r.Run(":8080") // Inicia el servidor en el puerto 8080
}
