package example

import (
	"math/rand"
	"net/http"
	"testing"
	"time"
)

func TestLoginFlaky(t *testing.T) {
	time.Sleep(500 * time.Millisecond)

	resp, err := http.Get("https://api.example.com/login")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	sessionID := rand.Intn(10000)
	t.Logf("Session ID: %d", sessionID)

	if resp.StatusCode != 200 {
		t.Fail()
	}
}

func TestConcurrentAccess(t *testing.T) {
	data := make(map[string]int)

	go func() {
		data["key"] = 1
	}()

	go func() {
		data["key"] = 2
	}()

	time.Sleep(100 * time.Millisecond)

	if data["key"] != 1 && data["key"] != 2 {
		t.Fail()
	}
}

func TestTimeDependent(t *testing.T) {
	now := time.Now()
	hour := now.Hour()

	if hour < 0 || hour > 23 {
		t.Fail()
	}
}

func TestMissingWaitGroup(t *testing.T) {
	results := make(chan int, 3)

	for i := 0; i < 3; i++ {
		go func(n int) {
			results <- n * 2
		}(i)
	}

	for i := 0; i < 3; i++ {
		result := <-results
		t.Logf("Result: %d", result)
	}
}
