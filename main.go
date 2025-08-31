package main

import (
	"log"
	"net/http"
	"chat-app/server"
)

func main() {
	server := server.NewServer()
	go server.HandleMessages()

	http.HandleFunc("/ws", server.HandleConnections)

	http.Handle("/", http.FileServer(http.Dir("./client")))

	log.Println("HTTP server started on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}

// 	err = rdb.Set(ctx, "mykey", "hello from go-redis", 0).Err()
// 	if err != nil {
// 		panic(err)
// 	}

// 	val, err := rdb.Get(ctx, "mykey").Result()
// 	if err == redis.Nil {
// 		fmt.Println("mykey does not exist")
// 	} else if err != nil {
// 		panic(err)
// 	} else {
// 		fmt.Println("mykey:", val)
// 	}

// 	err = rdb.Incr(ctx, "mycounter").Err()
// 	if err != nil {
// 		panic(err)
// 	}
// 	counter, err := rdb.Get(ctx, "mycounter").Result()
// 	if err != nil {
// 		panic(err)
// 	}
// 	fmt.Println("counter:", counter)

// 	err = rdb.LPush(ctx, "mylist", "apple", "banana", "cherry").Err()
// 	if err != nil {
// 		panic(err)
// 	}
// 	fruits, err := rdb.LRange(ctx, "mylist", 0, -1).Result()
// 	if err != nil {
// 		panic(err)
// 	}
// 	fmt.Println("fruits in mylist:", fruits)
// }
