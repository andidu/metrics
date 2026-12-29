package utils

import (
	"net"
	"net/http"
)

func GetIP(request *http.Request) string {
	ip, _, err := net.SplitHostPort(request.RemoteAddr)
	if err != nil {
		ip = request.RemoteAddr
	}
	return ip
}
