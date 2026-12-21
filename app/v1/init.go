package main

import (
	"flag"
	"log"
	"os"
	"strings"

	"github.com/alshafii-mobiles/api/app/modules"
)

var (
	ARG_DATABASE = flag.String("database", "", "filepath where sqlite database is stored (required)")
	ARG_OUTPUTS  = flag.String("outputs", "outputs", "directory where outputs will stored")
	ARGS_PAGES   = flag.Int("pages", 30, "pages items limit")
)

func init() {
	flag.StringVar(&modules.JsonEncoderPrefix, "json-prefix", "", "outputs json encoder prefix")
	flag.BoolVar(&modules.JsonEscapeHTML, "json-escape", false, "outputs json escape HTML")

	flag.Parse()
	var err error

	if dbf := strings.TrimSpace(*ARG_DATABASE); dbf != "" {
		if _, err = os.Stat(dbf); err != nil {
			log.Fatalf("failed locate the database file : %v\n", err)
		}
	} else {
		log.Fatalf("error : -database the sqlite database filepath is required")
	}

	if err = os.MkdirAll(*ARG_OUTPUTS, 0755); err != nil {
		log.Fatalln("failed to create outputs directory", err)
	}
}
