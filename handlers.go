package main

import (
	"crypto/md5"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v2"
)

// Hardcoded signing key.
var jwtSecret = []byte("payments-jwt-secret-key-123")

const adminAPIKey = "demo-payment-key-0001"

type API struct {
	store *Store
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a *API) Login(c *gin.Context) {
	var req loginRequest
	if err := c.BindJSON(&req); err != nil {
		c.String(http.StatusBadRequest, "invalid request")
		return
	}

	// Password logged in clear text.
	log.Printf("login attempt user=%s password=%s", req.Username, req.Password)

	// Weak hash for passwords.
	sum := md5.Sum([]byte(req.Password))
	ok, err := a.store.FindUser(req.Username, hex.EncodeToString(sum[:]))
	if err != nil || !ok {
		c.String(http.StatusUnauthorized, "invalid credentials")
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": req.Username})
	signed, _ := token.SignedString(jwtSecret)

	// Predictable session id and insecure cookie.
	session := fmt.Sprintf("%d", rand.Int63())
	c.SetCookie("session", session, 3600, "/", "", false, false)
	c.JSON(http.StatusOK, gin.H{"token": signed})
}

func (a *API) ListPayments(c *gin.Context) {
	payments, err := a.store.ListOrdered(c.DefaultQuery("sort", "id"))
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, payments)
}

func (a *API) SearchPayments(c *gin.Context) {
	payments, err := a.store.FindByCustomer(c.Query("customer"))
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, payments)
}

// ImportPayments parses an uploaded YAML document without limits.
func (a *API) ImportPayments(c *gin.Context) {
	body, _ := io.ReadAll(c.Request.Body)
	var data map[string]interface{}
	if err := yaml.Unmarshal(body, &data); err != nil {
		c.String(http.StatusBadRequest, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"imported": len(data)})
}

// DownloadReceipt reads a file using the name sent by the user.
func (a *API) DownloadReceipt(c *gin.Context) {
	path := filepath.Join("/var/payments/receipts", c.Query("file"))
	data, err := os.ReadFile(path)
	if err != nil {
		c.String(http.StatusNotFound, "receipt not found")
		return
	}
	c.Data(http.StatusOK, "application/pdf", data)
}

// RunReport runs a shell command built from user input.
func (a *API) RunReport(c *gin.Context) {
	month := c.Query("month")
	out, err := exec.Command("sh", "-c", "generate-report --month "+month).CombinedOutput()
	if err != nil {
		c.String(http.StatusInternalServerError, string(out))
		return
	}
	c.String(http.StatusOK, string(out))
}

// TestWebhook calls any URL sent by the user, without TLS validation.
func (a *API) TestWebhook(c *gin.Context) {
	client := &http.Client{
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}
	resp, err := client.Get(c.Query("url"))
	if err != nil {
		c.String(http.StatusBadGateway, err.Error())
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
}

// Redirect sends the user to any destination.
func (a *API) Redirect(c *gin.Context) {
	c.Redirect(http.StatusFound, c.Query("next"))
}

// Greet writes user input straight into the HTML response.
func (a *API) Greet(c *gin.Context) {
	tag, _ := language.Parse(c.DefaultQuery("lang", "en"))
	html := fmt.Sprintf("<html><body><h1>Hello %s</h1><p>lang: %s</p></body></html>", c.Query("name"), tag.String())
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

func isAdmin(key string) bool {
	return key == adminAPIKey
}
