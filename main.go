package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"os"
	"sync"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

type App struct {
	db        *sql.DB
	dbEnabled bool

	filePath string
	mu       sync.Mutex
	fileData map[string]int64
}

func main() {
	port := getEnv("APP_PORT", "8080")
	dbURL := os.Getenv("DATABASE_URL")
	filePath := getEnv("BACKUP_FILE", "hits_backup.json")

	app := &App{
		filePath: filePath,
		fileData: map[string]int64{},
	}

	// 加载磁盘备份
	app.loadFromFile()

	// 尝试连接 DB
	if dbURL != "" {
		db, err := sql.Open("postgres", dbURL)
		if err == nil && db.Ping() == nil {
			log.Println("Connected to PostgreSQL")
			app.db = db
			app.dbEnabled = true
		} else {
			log.Println("DB unavailable — fallback to file only")
		}
	}

	// 使用 Gin
	r := gin.Default()

	// 添加跨域支持
	r.Use(cors.Default())

	// 注册 API
	r.POST("/hit", app.handleHit)
	r.GET("/count", app.handleCount)

	log.Printf("Server listening on :%s\n", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

// ---------- API ----------

func (a *App) handleHit(c *gin.Context) {
	site := c.Query("site")
	if site == "" {
		c.JSON(400, gin.H{"error": "missing site"})
		return
	}

	if err := a.increment(site); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.Status(204)
}

func (a *App) handleCount(c *gin.Context) {
	site := c.Query("site")
	if site == "" {
		c.JSON(400, gin.H{"error": "missing site"})
		return
	}

	count, err := a.getCount(site)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"pv": count})
}

// ---------- Core logic ----------

func (a *App) increment(site string) error {
	if a.dbEnabled {
		_, err := a.db.Exec(`
			INSERT INTO site_hits(site, hits)
			VALUES ($1, 1)
			ON CONFLICT (site)
			DO UPDATE SET hits = site_hits.hits + 1
		`, site)

		if err == nil {
			return nil
		}

		log.Println("DB error — fallback to file:", err)
		a.dbEnabled = false
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.fileData[site]++
	return a.saveToFile()
}

func (a *App) getCount(site string) (int64, error) {
	if a.dbEnabled {
		var c int64
		err := a.db.QueryRow(`
			SELECT hits FROM site_hits WHERE site=$1
		`, site).Scan(&c)

		if err == nil {
			return c, nil
		}

		if !errors.Is(err, sql.ErrNoRows) {
			log.Println("DB error — fallback to file:", err)
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	return a.fileData[site], nil
}

// ---------- File backup ----------

func (a *App) loadFromFile() {
	b, err := os.ReadFile(a.filePath)
	if err != nil {
		return
	}

	_ = json.Unmarshal(b, &a.fileData)
}

func (a *App) saveToFile() error {
	b, _ := json.MarshalIndent(a.fileData, "", "  ")
	return os.WriteFile(a.filePath, b, 0644)
}

// ---------- Helpers ----------

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
