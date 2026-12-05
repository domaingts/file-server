package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

func main() {
	fp := os.Getenv("FILE_SERVER_CONFIG_PATH")
	if fp == "" {
		panic("filepath is empty")
	}

	var err error
	fp, err = filepath.Abs(fp)
	if err != nil {
		panic(fmt.Errorf("failed to get abs path %v", err))
	}

	_, err = os.Stat(fp)
	if err != nil {
		panic(fmt.Errorf("read file info error: %v", err))
	}
	passBytes := make([]byte, 64)
	_, err = io.ReadFull(rand.Reader, passBytes)
	if err != nil {
		panic(err)
	}
	password := base64.RawURLEncoding.EncodeToString(passBytes)
	fmt.Println("generate new password", password)

	r := gin.Default()
	g := r.Group("/", validatePathID(password))
	g.GET("/clash/:id", validateUA("FlClash"), func(ctx *gin.Context) {
		ctx.File(fp)
	})

	g.GET("/anywhere/:id", validateUA("Anywhere"), validateCustomHeader("X-Anywhere-Format", "ajson/1"), func(ctx *gin.Context) {
		path := os.Getenv("ANYWHERE_CONFIG_PATH")
		if path == "" {
			slog.Warn("env ANYWHERE_CONFIG_PATH doesn't exist")
			ctx.Status(http.StatusNotFound)
			return
		}
		ctx.File(path)
	})

	port := ":8080"
	fmt.Printf("starting the http server, port: %s\n", port)
	err = r.Run(port)
	if err != nil {
		panic("failed to run the web server")
	}
}

func validateUA(snippet string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if ua := ctx.GetHeader("User-Agent"); ua == "" || !strings.Contains(ua, snippet) {
			slog.Warn("receive invalid ua", slog.String("want", snippet), slog.String("get", ua))
			ctx.AbortWithStatus(http.StatusNotFound)
			return
		}
		ctx.Next()
	}
}

func validateCustomHeader(header, value string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if header := ctx.GetHeader(header); header != value {
			slog.Warn("invalid custom header checking", slog.String("want", value), slog.String("get", header))
			ctx.AbortWithStatus(http.StatusNotFound)
			return
		}
		ctx.Next()
	}
}

func validatePathID(id string) gin.HandlerFunc {
	expected := sha256.Sum256([]byte(id))
	return func(ctx *gin.Context) {
		actual := sha256.Sum256([]byte(ctx.Param("id")))

		if subtle.ConstantTimeCompare(expected[:], actual[:]) != 1 {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		ctx.Next()
	}
}
