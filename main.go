package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/gorilla/websocket"
)

func server() error {
	appName := "iso8583router"

	params := RufsParams{
		OpenapiFileName:        fmt.Sprintf("data/openapi-%s.json", appName),
		AppName:                appName,
		ApiPath:                "rest",
		Port:                   8080,
		RequestBodyContentType: "application/json",
	}

	fsPrefix := ""

	{
		testPath := "rufs-iso8583router-go/"
		path, err := os.Getwd()

		if err != nil {
			return err
		}

		path = filepath.Join(path, testPath)

		info, err := os.Stat(path)

		if err == nil && info.IsDir() {
			fsPrefix = testPath
		}
	}

	db_uri := BuildDBURI(nil, nil, nil, nil, &params.AppName, nil)
	migrationPath := fmt.Sprintf("%ssql", fsPrefix)
	rufs, err := Connect(&db_uri, &migrationPath, &params)

	if err != nil {
		return err
	}

	//httpServer             *http.Server
	httpServer := &http.Server{Addr: fmt.Sprintf("0.0.0.0:%d", params.Port)}

	http.HandleFunc("/webapp/", func(res http.ResponseWriter, req *http.Request) {
		name := req.RequestURI
		folder := path.Join(fsPrefix, "webapp")
		absFolder, _ := filepath.Abs(folder)
		fileName := path.Join(absFolder, name)

		if fileInfo, err := os.Stat(fileName); err == nil && !fileInfo.IsDir() {
			http.ServeFile(res, req, fileName)
			log.Printf("[RufsMicroService.Init] served file : %s : %s : %s", folder, req.RequestURI, fileName)
		} else {
			log.Printf("[RufsMicroService.HandleFunc] : searching file %s is not result", req.RequestURI)
			res.WriteHeader(http.StatusBadRequest)
			res.Write([]byte{})
		}
	})

	http.HandleFunc("/pkg/", func(res http.ResponseWriter, req *http.Request) {
		name := req.RequestURI
		folder := path.Join(fsPrefix)
		absFolder, _ := filepath.Abs(folder)
		fileName := path.Join(absFolder, name)

		if fileInfo, err := os.Stat(fileName); err == nil && !fileInfo.IsDir() {
			http.ServeFile(res, req, fileName)
			log.Printf("[RufsMicroService.Init] served file : %s : %s : %s", folder, req.RequestURI, fileName)
		} else {
			log.Printf("[RufsMicroService.HandleFunc] : searching file %s is not result", req.RequestURI)
			res.WriteHeader(http.StatusBadRequest)
			res.Write([]byte{})
		}
	})

	http.HandleFunc("/", func(res http.ResponseWriter, req *http.Request) {
		name := req.RequestURI

		if strings.HasSuffix(name, "/") {
			name = name + "index.html"
		}

		folder := path.Join(fsPrefix, "webapp")
		absFolder, _ := filepath.Abs(folder)
		fileName := path.Join(absFolder, name)

		if fileInfo, err := os.Stat(fileName); err == nil && !fileInfo.IsDir() {
			http.ServeFile(res, req, fileName)
			log.Printf("[RufsMicroService.Init] served file : %s : %s : %s", folder, req.RequestURI, fileName)
		} else {
			log.Printf("[RufsMicroService.HandleFunc] : searching file %s is not result", req.RequestURI)
			res.WriteHeader(http.StatusBadRequest)
			res.Write([]byte{})
		}
	})

	http.HandleFunc("/"+params.ApiPath+"/", func(res http.ResponseWriter, req *http.Request) {
		buf, _ := io.ReadAll(req.Body)
		rdr1 := io.NopCloser(bytes.NewBuffer(buf))
		rdr2 := io.NopCloser(bytes.NewBuffer(buf))
		log.Printf("authorization='%s';", req.Header.Get("Authorization"))
		log.Printf("curl -X '%s' %s -d '%s' -H \"Authorization: $authorization\";", req.Method, req.RequestURI, rdr1)
		req.Body = rdr2
		res.Header().Set("Access-Control-Allow-Origin", "*")
		res.Header().Set("Access-Control-Allow-Methods", "GET, PUT, OPTIONS, POST, DELETE")
		res.Header().Set("Access-Control-Allow-Headers", req.Header.Get("Access-Control-Request-Headers"))

		if req.Method == http.MethodOptions {
			fmt.Fprint(res, "Ok")
			return
		}

		ret := rufs.OnRequest(req)
		res.Header().Set("Content-Type", ret.ContentType)
		res.WriteHeader(ret.StatusCode)
		res.Write(ret.Body)
	})

	upgrader := websocket.Upgrader{}
	log.Printf("[RufsMicroService.Init] : websocket")

	http.HandleFunc("/websocket", func(w http.ResponseWriter, req *http.Request) {
		log.Printf("[RufsMicroService.HandleFunc] : received websocket request %s from %s", req.RequestURI, req.RemoteAddr)
		connection, err := upgrader.Upgrade(w, req, nil)

		if err != nil {
			log.Print("upgrade:", err)
			return
		}

		defer connection.Close()

		for {
			messageType, message, err := connection.ReadMessage()

			if err != nil {
				log.Println("read:", err)
				break
			}

			if messageType != 1 {
				log.Println("Invalid Message Type:", messageType)
				break
			}

			rufs.OnWsMessageFromClient(connection, string(message))
		}
	})

	log.Print("[RufsMicroService.Listen]")
	return httpServer.ListenAndServe()
}

func main() {
	if err := server(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("[ISO 8583 Router] Server.Listen : %s", err)
	}
}
