package cache_test

import (
	"fmt"

	"github.com/therenotomorrow/cache"
)

func ExampleCache() {
	var userID any

	cacher := cache.New()

	cacher.Set("userId", 42)

	userID = cacher.Get("userId")
	fmt.Println(userID)

	cacher.Delete("userId")

	userID = cacher.Get("userId")
	fmt.Println(userID)

	// Output:
	// 42
	// <nil>
}
