package main

import (
	"fmt"
	"os"

	"ariga.io/atlas-provider-gorm/gormschema"

	"github.com/insomnia/xbuddy/internal/infrastructure/persistence/models"
)

func main() {
	loader := gormschema.New("sqlite")
	sql, err := loader.Load(
		models.User{},
		models.TrafficSnapshot{},
		models.InboundInfo{},
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(sql)
}
