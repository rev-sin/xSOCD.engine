package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"xSOCD.engine/internal/database"
	"xSOCD.engine/internal/handlers"
)

func main() {
	database.Init()

	r := gin.Default()
	r.Use(handlers.CORSMiddleware())
	r.MaxMultipartMemory = 8 << 20

	api := r.Group("/api/v1")
	{
		api.GET("/version", handlers.GetVersion)
		api.GET("/config", handlers.GetConfig)
		api.POST("/submissions", handlers.SubmitAssignment)

		admin := api.Group("/admin")
		{
			admin.PATCH("/sets/:id", handlers.ToggleSet)
			admin.GET("/submissions", handlers.GetSubmissions)
			admin.GET("/sets", handlers.GetAllSets)
		}
	}

	fmt.Println("\n 🚀 xSOCD.engine v1.0 is online")
	fmt.Println("   Listening on :8080")
	fmt.Println("   Storage Root: ./storage")

	r.Run(":8080")
}
