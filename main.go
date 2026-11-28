package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type RollResult struct {
	ID       int       `json:"id"`
	Notation string    `json:"notation"`
	Results  []int     `json:"results"`
	Total    int       `json:"total"`
	RolledAt time.Time `json:"rolled_at"`
}

type RollStore struct {
	mu      sync.RWMutex
	rolls   []RollResult
	counter int
}

func (s *RollStore) Add(r RollResult) RollResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counter++
	r.ID = s.counter
	s.rolls = append(s.rolls, r)
	return r
}

func (s *RollStore) GetAll() []RollResult {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]RollResult, len(s.rolls))
	copy(result, s.rolls)
	return result
}

func (s *RollStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rolls = nil
	s.counter = 0
}

var store = &RollStore{}

func parseDiceNotation(notation string) (int, int, error) {
	parts := strings.Split(strings.ToLower(notation), "d")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("formato inválido: use NdM (ex: 2d6, 1d20)")
	}
	count, err := strconv.Atoi(parts[0])
	if err != nil || count < 1 || count > 100 {
		return 0, 0, fmt.Errorf("número de dados inválido: deve ser entre 1 e 100")
	}
	sides, err := strconv.Atoi(parts[1])
	if err != nil || sides < 2 || sides > 1000 {
		return 0, 0, fmt.Errorf("número de faces inválido: deve ser entre 2 e 1000")
	}
	return count, sides, nil
}

func rollDice(c *gin.Context) {
	var req struct {
		Notation string `json:"notation" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "campo 'notation' é obrigatório (ex: 2d6)"})
		return
	}

	count, sides, err := parseDiceNotation(req.Notation)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	results := make([]int, count)
	total := 0
	for i := 0; i < count; i++ {
		results[i] = rng.Intn(sides) + 1
		total += results[i]
	}

	roll := store.Add(RollResult{
		Notation: req.Notation,
		Results:  results,
		Total:    total,
		RolledAt: time.Now().UTC(),
	})

	c.JSON(http.StatusOK, roll)
}

func getHistory(c *gin.Context) {
	rolls := store.GetAll()
	if rolls == nil {
		rolls = []RollResult{}
	}
	c.JSON(http.StatusOK, rolls)
}

func clearHistory(c *gin.Context) {
	store.Clear()
	c.JSON(http.StatusOK, gin.H{"message": "histórico limpo com sucesso"})
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func setupRouter() *gin.Engine {
	r := gin.Default()
	r.POST("/roll", rollDice)
	r.GET("/history", getHistory)
	r.DELETE("/history", clearHistory)
	r.GET("/health", healthCheck)
	return r
}

func main() {
	r := setupRouter()
	r.Run(":8080")
}
