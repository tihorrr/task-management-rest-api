package middleware

import (
	"errors"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"golang.org/x/time/rate"
)

var (
	mu            sync.Mutex
	clients       = make(map[string]*RateLimiterClient)
	endpointRates = make(map[string]*rate.Limiter)
)

type RateLimiterClient struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func init() {
	go cleanUpClients()
}

func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {

		if os.Getenv("ENABLE_RATE_LIMITER") == "Y" {

			ip, err := getNetworkIP()
			if err != nil {
				log.Error("@RateLimiter Failed to find IP address", err)
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Failed to find IP address"})
				return
			}

			endpoint := c.FullPath()
			limiter, ok := endpointRates[endpoint]
			if !ok {
				log.Error("@RateLimiter Rate limiter not configured for this endpoint ", endpoint)

				//set default rate limiter for all other routes
				limiter = rate.NewLimiter(10, 20)
			}

			mu.Lock()

			clientKey := ip + ":" + endpoint
			if _, found := clients[clientKey]; !found {

				clients[clientKey] = &RateLimiterClient{limiter: limiter}
			}

			clients[clientKey].lastSeen = time.Now()
			mu.Unlock()

			if !clients[clientKey].limiter.Allow() {
				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
				return
			}
		}
		c.Next()
	}
}

func cleanUpClients() {
	for {
		time.Sleep(time.Minute)
		mu.Lock()
		for ip, c := range clients {
			t, _ := strconv.Atoi(os.Getenv("BURST_LAST_SEEN"))
			if time.Since(c.lastSeen) > time.Duration(t)*time.Second {
				delete(clients, ip)
			}
		}
		mu.Unlock()
	}
}

func getNetworkIP() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}

	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			return "", err
		}

		for _, addr := range addrs {
			switch v := addr.(type) {
			case *net.IPNet:
				if !v.IP.IsLoopback() && v.IP.To4() != nil {
					return v.IP.String(), nil
				}
			}
		}
	}
	return "", errors.New("No network IP found")
}
