package main

import (
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/app/config"
	"github.com/mytheresa/go-hiring-challenge/app/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %s", err)
	}

	db, closeDB, err := database.Open(cfg.Postgres)
	if err != nil {
		log.Fatalf("open database: %s", err)
	}
	defer closeDB()

	dir := cfg.SQLDir
	if dir == "" {
		log.Fatal("POSTGRES_SQL_DIR is required")
	}

	files, err := os.ReadDir(dir)
	if err != nil {
		log.Fatalf("reading directory failed: %v", err)
	}

	var sqlFiles []os.DirEntry
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".sql") {
			sqlFiles = append(sqlFiles, file)
		}
	}
	sort.Slice(sqlFiles, func(i, j int) bool {
		return sqlFiles[i].Name() < sqlFiles[j].Name()
	})

	for _, file := range sqlFiles {
		path := filepath.Join(dir, file.Name())

		content, err := os.ReadFile(path)
		if err != nil {
			log.Printf("reading file %s failed: %v", file.Name(), err)
		}

		sql := string(content)
		if err := db.Exec(sql).Error; err != nil {
			log.Printf("executing %s failed: %v", file.Name(), err)
			return
		}

		log.Printf("Executed %s successfully\n", file.Name())
	}
}
