package env

import (
	"errors"
	"strconv"
	"strings"
)

func validateAddress(host, port string) error {
	if strings.TrimSpace(host) == "" {
		return errors.New("host is required")
	}

	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return errors.New("port must be a number between 1 and 65535")
	}

	return nil
}
