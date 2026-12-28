package main

import (
    "fmt"
    "log"
    "net/http"
    "os"
)

func main() {
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "text/html; charset=utf-8")

        fmt.Fprint(w, `
        <!DOCTYPE html>
        <html>
        <head>
            <title>My Go Site</title>
            <style>
                body {
                    background: #111;
                    color: white;
                    font-family: Arial;
                    text-align: center;
                    padding-top: 20vh;
                }
                h1 { color: #00e5ff; }
            </style>
        </head>
        <body>
            <h1>Привет, мир!</h1>
            <p>Мой сервер на Go работает!</p>
        </body>
        </html>
        `)
    })

    log.Println("Server started on port", port)
    log.Fatal(http.ListenAndServe(":"+port, nil))
}