package main

import "github.com/alshafii-mobiles/api/app/modules"

func main() {
	sqlite, err := modules.Sqlite(*ARG_DATABASE, modules.SqliteFlags)
	if err != nil {
		panic(err)
	}

	defer sqlite.Close()

	if err = sqlite.CheckJSON(); err != nil {
		panic(err)
	}

	if err := brands(&sqlite); err != nil {
		panic(err)
	}

	if err := pages(&sqlite); err != nil {
		panic(err)
	}

	if err := models(&sqlite); err != nil {
		panic(err)
	}

	if err := specs(&sqlite); err != nil {
		panic(err)
	}
}
