package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/example/zkproofs-go/internal/store"
	"github.com/example/zkproofs-go/internal/zk"
	"math/big"
	"encoding/json"
)

func NewServer(db *store.DB) *gin.Engine {
	r := gin.Default()
	r.POST("/keys", func(c *gin.Context) {
		label := c.PostForm("label")
		x, h, err := zk.GenerateKey()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		km := store.KeyModel{Label: label, PubX: x.String(), PubY: h.String()}
		if err := db.Create(&km).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"id": km.ID, "pub": h.String()})
	})

	r.POST("/schnorr/prove", func(c *gin.Context) {
		var req struct {
			KeyID uint   `json:"key_id"`
			Msg   string `json:"msg"`
		}
		if err := c.BindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
		var km store.KeyModel
		if err := db.First(&km, req.KeyID).Error; err != nil { c.JSON(http.StatusNotFound, gin.H{"error": "key not found"}); return }
		// For demo, interpret PubX as secret stored in DB (insecure). Real systems never store secrets like this.
		secret := new(big.Int)
		secret.SetString(km.PubX, 10)
		commit, challenge, response, err := zk.SchnorrProve(secret, []byte(req.Msg))
		if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
		payload := map[string]string{"commit": commit.String(), "challenge": challenge.String(), "response": response.String()}
		b, _ := json.Marshal(payload)
		pm := store.ProofModel{KeyID: km.ID, Type: "schnorr", Payload: string(b), Valid: true}
		db.Create(&pm)
		c.JSON(http.StatusOK, gin.H{"proof": payload})
	})

	r.POST("/schnorr/verify", func(c *gin.Context) {
		var req struct {
			Pub     string `json:"pub"`
			Msg     string `json:"msg"`
			Commit  string `json:"commit"`
			Challenge string `json:"challenge"`
			Response  string `json:"response"`
		}
		if err := c.BindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
		pub := new(big.Int)
		pub.SetString(req.Pub, 10)
		commit := new(big.Int); commit.SetString(req.Commit, 10)
		challenge := new(big.Int); challenge.SetString(req.Challenge, 10)
		response := new(big.Int); response.SetString(req.Response, 10)
		ok := zk.SchnorrVerify(pub, []byte(req.Msg), commit, challenge, response)
		c.JSON(http.StatusOK, gin.H{"valid": ok})
	})

	r.GET("/acc/state", func(c *gin.Context) {
		// ephemeral accumulator demo
		a := zk.NewAccumulator()
		items := c.QueryArray("item")
		for _, it := range items { a.Add(it) }
		c.JSON(http.StatusOK, gin.H{"state": a.State()})
	})

	return r
}
