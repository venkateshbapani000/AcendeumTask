package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type Response struct {
	UserID  int  `json:"user_id"`
	Correct bool `json:"correct"`
}

/*
	Game Engine
	Determines first correct answer
*/

type GameEngine struct {
	winner int
	once   sync.Once
}

var engine = GameEngine{}

func (g *GameEngine) Evaluate(userID int, correct bool) {

	if correct {
		g.once.Do(func() {
			g.winner = userID
			fmt.Println("Winner is user:", userID)
		})
	}
}


func submitHandler(c *gin.Context) {

	var req Response

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request",
		})
		return
	}

	engine.Evaluate(req.UserID, req.Correct)

	c.JSON(http.StatusOK, gin.H{
		"status": "received",
	})
}


func simulateUsers(n int) {

	for i := 1; i <= n; i++ {

		go func(id int) {

			// random delay 10-1000ms
			delay := rand.Intn(991) + 10
			time.Sleep(time.Millisecond * time.Duration(delay))

			payload := Response{
				UserID:  id,
				Correct: rand.Intn(2) == 1,
			}

			body, _ := json.Marshal(payload)

			http.Post(
				"http://localhost:8080/submit",
				"application/json",
				bytes.NewBuffer(body),
			)

		}(i)
	}
}

func main() {

	rand.Seed(time.Now().UnixNano())

	router := gin.Default()

	router.POST("/submit", submitHandler)

	// start mock users
	go simulateUsers(1000)

	fmt.Println("Server running on :8080")

	router.Run(":8080")
}

