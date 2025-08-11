package main 

import (
  "fmt"
  "log"
  "net/http"
  "context"
  "github.com/redis/go-redis/v9"
  "html/template"
)

var ctx = context.Background()
var homeTemplate = template.Must(template.ParseFiles("index.html"))


var rds = redis.NewClient(&redis.Options{
  Addr: "localhost:6379",
  DB: 0,
})

func healthCheck(w http.ResponseWriter, r *http.Request){
  fmt.Fprintln(w, "last christmas, I gave you my heart.")
}

func shorten(w http.ResponseWriter, r *http.Request){
  fmt.Printf("shortening")
}

func home(w http.ResponseWriter, r *http.Request){
  if r.Method != http.MethodGet{
    http.Error(w, "Method not supported", http.StatusMethodNotAllowed)
    return
  }

  if err := homeTemplate.Execute(w, nil); err != nil {
    log.Printf("Error rendering home, homeboy.")
    http.Error(w, "Internal Server Error", http.StatusInternalServerError)
  }

  fmt.Printf("shortening")
}


func main(){
  pong, err := rds.Ping(ctx).Result()
  if err != nil {
    log.Fatalf("Could not connect to redis: %v", err)
  }
  fmt.Printf("Redis is ours: %s\n", pong)
  http.HandleFunc("/", home)
  http.HandleFunc("/health", healthCheck)
  http.HandleFunc("/shorten", healthCheck)
  fmt.Println("serving at 8000")
  http.ListenAndServe(":8000", nil)
}
