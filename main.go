package main

import (
	"github.com/hzy/go-short-sighted-journal/db"
	"github.com/hzy/go-short-sighted-journal/router"
)

func main() {
	db.Init()

	r := router.SetupRouter()
	r.Run(":8080")
}
