package main

import "fmt"

func main() {
	fmt.Println("Hello, Bounty Hunter!")
}


// RateLimit holds secondary rate limit information
type RateLimit struct {
    Limit     int
    Remaining int
    Reset     int64
    RetryAfter int
}

// GetRateLimit returns the rate limit for the current request
func GetRateLimit(resp *http.Response) *RateLimit {
    return &RateLimit{
        Limit:     getHeaderInt(resp, "X-RateLimit-Limit"),
        Remaining: getHeaderInt(resp, "X-RateLimit-Remaining"),
        Reset:     getHeaderInt64(resp, "X-RateLimit-Reset"),
        RetryAfter: getHeaderInt(resp, "Retry-After"),
    }
}

func getHeaderInt(resp *http.Response, key string) int {
    val := resp.Header.Get(key)
    if val == "" {
        return 0
    }
    n := 0
    for _, c := range val {
        if c >= '0' && c <= '9' {
            n = n*10 + int(c-'0')
        }
    }
    return n
}

func getHeaderInt64(resp *http.Response, key string) int64 {
    return int64(getHeaderInt(resp, key))
}
